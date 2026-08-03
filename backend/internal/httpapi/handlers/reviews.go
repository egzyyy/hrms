package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hrms/backend/internal/db"
	"hrms/backend/internal/dto"
	"hrms/backend/internal/httpapi"
)

// ListForReviewer handles GET /reviews/reviewer: the calling manager's direct
// reports, each paired with their most recent review (if any) so the UI can show
// who is due. A missing review (ErrNoRows) is expected and left as nil — only a
// real DB error aborts the request.
func (h *Handlers) ListForReviewer(w http.ResponseWriter, r *http.Request) {
	empID, ok := callerEmployeeID(r)
	if !ok {
		httpapi.Error(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	reports, err := h.q.ListEmployeesByManager(r.Context(), &empID)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load reports")
		return
	}
	out := make([]dto.ReviewTarget, 0, len(reports))
	for _, e := range reports {
		target := dto.ReviewTarget{Employee: dto.FromEmployee(e)}
		if last, err := h.q.LatestReviewForEmployee(r.Context(), e.ID); err == nil {
			rv := dto.FromReview(last)
			target.LastReview = &rv
		} else if !errors.Is(err, pgx.ErrNoRows) {
			httpapi.Error(w, http.StatusInternalServerError, "could not load reviews")
			return
		}
		out = append(out, target)
	}
	httpapi.JSON(w, http.StatusOK, out)
}

// CreateReview handles POST /reviews: a manager/admin writes a performance
// review. The reviewer is taken from the token (you can't submit as someone
// else). Ratings is a flexible map, so it's stored as JSON in a single column
// rather than as fixed table columns. Manager/admin only.
func (h *Handlers) CreateReview(w http.ResponseWriter, r *http.Request) {
	reviewerID, ok := callerEmployeeID(r)
	if !ok {
		httpapi.Error(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	var in dto.ReviewInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpapi.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	empID, err := uuid.Parse(in.EmployeeID)
	if err != nil {
		httpapi.Error(w, http.StatusBadRequest, "invalid employeeId")
		return
	}
	// Serialize the ratings map to JSON bytes for the jsonb column.
	ratings, err := json.Marshal(in.Ratings)
	if err != nil {
		httpapi.Error(w, http.StatusBadRequest, "invalid ratings")
		return
	}
	review, err := h.q.CreateReview(r.Context(), db.CreateReviewParams{
		EmployeeID: empID, ReviewerID: reviewerID, Cycle: in.Cycle, Ratings: ratings,
		Strengths: in.Strengths, Improvements: in.Improvements, Comments: in.Comments,
	})
	if err != nil {
		httpapi.Error(w, http.StatusBadRequest, "could not create review")
		return
	}
	httpapi.JSON(w, http.StatusCreated, dto.FromReview(review))
}

// ReviewsForEmployee handles GET /employees/{id}/reviews: all reviews for one
// employee. Access is row-level (see canViewReviews) rather than a flat role
// check, so it's enforced here in the handler.
func (h *Handlers) ReviewsForEmployee(w http.ResponseWriter, r *http.Request) {
	caller, _ := httpapi.CallerFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpapi.Error(w, http.StatusNotFound, "not found")
		return
	}
	if !h.canViewReviews(r, caller, id) {
		httpapi.Error(w, http.StatusForbidden, "forbidden")
		return
	}
	revs, err := h.q.ListReviewsByEmployee(r.Context(), id)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load reviews")
		return
	}
	out := make([]dto.Review, 0, len(revs))
	for _, rv := range revs {
		out = append(out, dto.FromReview(rv))
	}
	httpapi.JSON(w, http.StatusOK, out)
}

// canViewReviews implements who may read a given employee's reviews: admins see
// everyone; managers see their own reviews and those of their direct reports;
// everyone else sees only their own. This mirrors canViewEmployee but adds the
// DB lookup needed to confirm a manager/report relationship.
func (h *Handlers) canViewReviews(r *http.Request, caller httpapi.Caller, target uuid.UUID) bool {
	switch caller.Role {
	case "admin":
		return true
	case "manager":
		if caller.EmployeeID == target.String() {
			return true
		}
		emp, err := h.q.GetEmployee(r.Context(), target)
		return err == nil && emp.ManagerID != nil && emp.ManagerID.String() == caller.EmployeeID
	default:
		return caller.EmployeeID == target.String()
	}
}

// AcknowledgeReview handles POST /reviews/{id}/acknowledge: the reviewed employee
// marks their review as seen. Only the review's own subject may acknowledge it.
func (h *Handlers) AcknowledgeReview(w http.ResponseWriter, r *http.Request) {
	empID, ok := callerEmployeeID(r)
	if !ok {
		httpapi.Error(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpapi.Error(w, http.StatusNotFound, "not found")
		return
	}
	review, err := h.q.GetReview(r.Context(), id)
	if err != nil {
		httpapi.Error(w, http.StatusNotFound, "not found")
		return
	}
	if review.EmployeeID != empID {
		httpapi.Error(w, http.StatusForbidden, "forbidden")
		return
	}
	updated, err := h.q.SetReviewStatus(r.Context(), db.SetReviewStatusParams{ID: id, Status: "Acknowledged"})
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not acknowledge")
		return
	}
	httpapi.JSON(w, http.StatusOK, dto.FromReview(updated))
}
