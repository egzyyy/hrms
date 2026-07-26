package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"hrms/backend/internal/db"
	"hrms/backend/internal/dto"
	"hrms/backend/internal/httpapi"
	"hrms/backend/internal/service"
)

// computePerformance scores every active employee. Shared by the performance
// endpoints, the admin dashboard, and notifications.
func (h *Handlers) computePerformance(ctx context.Context) ([]dto.PerformanceRecord, error) {
	active, err := h.q.ListActiveEmployees(ctx)
	if err != nil {
		return nil, err
	}
	reviews, err := h.q.ListReviewsForActiveEmployees(ctx)
	if err != nil {
		return nil, err
	}
	byEmp := map[uuid.UUID][]db.Review{}
	for _, rv := range reviews {
		byEmp[rv.EmployeeID] = append(byEmp[rv.EmployeeID], rv)
	}

	out := make([]dto.PerformanceRecord, 0, len(active))
	for _, e := range active {
		revs := byEmp[e.ID]
		var values []int
		for _, rv := range revs {
			m := map[string]int{}
			_ = json.Unmarshal(rv.Ratings, &m)
			for _, v := range m {
				values = append(values, v)
			}
		}
		work := service.WorkScore(values)
		overall := service.OverallScore(e.AttendanceRate, work)
		rating := service.Rating(overall)

		comment := ""
		if len(revs) > 0 {
			sort.Slice(revs, func(i, j int) bool { return revs[i].Cycle > revs[j].Cycle })
			comment = revs[0].Comments
		}
		out = append(out, dto.PerformanceRecord{
			EmployeeID: e.ID.String(), Name: e.Name, Department: e.Department, Title: e.Title,
			AttendanceScore: e.AttendanceRate, WorkScore: work, OverallScore: overall, Rating: rating,
			HasManagerReport: len(revs) > 0, Flagged: rating == "Needs attention", ManagerComment: comment,
		})
	}
	// Worst performers first.
	sort.SliceStable(out, func(i, j int) bool { return out[i].OverallScore < out[j].OverallScore })
	return out, nil
}

func (h *Handlers) ListPerformance(w http.ResponseWriter, r *http.Request) {
	records, err := h.computePerformance(r.Context())
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not compute performance")
		return
	}
	httpapi.JSON(w, http.StatusOK, records)
}

func (h *Handlers) GetPerformance(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpapi.Error(w, http.StatusNotFound, "not found")
		return
	}
	records, err := h.computePerformance(r.Context())
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not compute performance")
		return
	}
	var found *dto.PerformanceRecord
	for i := range records {
		if records[i].EmployeeID == id.String() {
			found = &records[i]
			break
		}
	}
	if found == nil {
		httpapi.Error(w, http.StatusNotFound, "not found")
		return
	}
	revs, err := h.q.ListReviewsByEmployee(r.Context(), id)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load reviews")
		return
	}
	reviews := make([]dto.Review, 0, len(revs))
	for _, rv := range revs {
		reviews = append(reviews, dto.FromReview(rv))
	}
	httpapi.JSON(w, http.StatusOK, dto.PerformanceDetail{
		PerformanceRecord: *found,
		Reviews:           reviews,
		Recommendation:    service.Recommendation(found.Rating),
	})
}
