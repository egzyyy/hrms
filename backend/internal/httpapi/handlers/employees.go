package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"hrms/backend/internal/db"
	"hrms/backend/internal/dto"
	"hrms/backend/internal/httpapi"
)

// isUniqueViolation reports whether err is a Postgres unique-constraint failure
// (SQL state 23505). We use it to turn "duplicate email" DB errors into a clean
// 409 Conflict response instead of a generic 500. errors.As digs through the
// wrapped error chain to find the underlying pgconn.PgError.
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// ListEmployees handles GET /employees: returns every employee as a JSON array.
// Restricted to admins by RequireRole in the router.
func (h *Handlers) ListEmployees(w http.ResponseWriter, r *http.Request) {
	rows, err := h.q.ListEmployees(r.Context())
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not list employees")
		return
	}
	// Build the response as DTOs. Start length 0 (not len(rows)) so we append
	// real rows rather than leaving empty ones in front; the 0,len form also
	// guarantees the JSON is [] and never null when there are no employees.
	out := make([]dto.Employee, 0, len(rows))
	for _, e := range rows {
		out = append(out, dto.FromEmployee(e))
	}
	httpapi.JSON(w, http.StatusOK, out)
}

// GetEmployee handles GET /employees/{id}: returns one employee. Any logged-in
// user may call it, but canViewEmployee then enforces row-level access (you
// can't view someone you're not allowed to see) — hence no RequireRole here.
func (h *Handlers) GetEmployee(w http.ResponseWriter, r *http.Request) {
	caller, _ := httpapi.CallerFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpapi.Error(w, http.StatusNotFound, "not found")
		return
	}
	emp, err := h.q.GetEmployee(r.Context(), id)
	if err != nil {
		// pgx.ErrNoRows means "no such employee" -> 404. Any other error is an
		// actual database problem -> 500. Distinguishing the two is important:
		// don't tell the client "server error" when the row just doesn't exist.
		if errors.Is(err, pgx.ErrNoRows) {
			httpapi.Error(w, http.StatusNotFound, "not found")
			return
		}
		httpapi.Error(w, http.StatusInternalServerError, "could not load employee")
		return
	}
	if !canViewEmployee(caller, emp) {
		httpapi.Error(w, http.StatusForbidden, "forbidden")
		return
	}
	httpapi.JSON(w, http.StatusOK, dto.FromEmployee(emp))
}

// canViewEmployee: admin any; manager own report or self; employee self only.
func canViewEmployee(c httpapi.Caller, emp db.Employee) bool {
	switch c.Role {
	case "admin":
		return true
	case "manager":
		if emp.ID.String() == c.EmployeeID {
			return true
		}
		return emp.ManagerID != nil && emp.ManagerID.String() == c.EmployeeID
	default:
		return emp.ID.String() == c.EmployeeID
	}
}

// CreateEmployee handles POST /employees: creates a new employee from the JSON
// body. Admin-only. It follows the standard write-handler shape — decode the
// body, validate & convert fields, insert, then respond with the created row.
func (h *Handlers) CreateEmployee(w http.ResponseWriter, r *http.Request) {
	// Step 1: decode the incoming JSON into our input struct.
	var in dto.EmployeeInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpapi.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	// Step 2: convert string fields into the real types the DB needs, rejecting
	// bad input with 400 before we touch the database.
	mgr, err := parseManager(in.ManagerID) // optional manager UUID
	if err != nil {
		httpapi.Error(w, http.StatusBadRequest, "invalid managerId")
		return
	}
	sd, err := time.Parse(dto.DateFmt, in.StartDate) // "2006-01-02" -> time.Time
	if err != nil {
		httpapi.Error(w, http.StatusBadRequest, "invalid startDate")
		return
	}
	// Step 3: insert. AttendanceRate defaults to 96 for a brand-new hire.
	emp, err := h.q.CreateEmployee(r.Context(), db.CreateEmployeeParams{
		Name: in.Name, Email: in.Email, Phone: in.Phone, Department: in.Department,
		Title: in.Title, ManagerID: mgr, StartDate: sd, BaseSalary: in.BaseSalary,
		Role: in.Role, AttendanceRate: 96,
	})
	if err != nil {
		// A duplicate email trips the unique constraint -> report 409 Conflict
		// so the front-end can show "that email is taken" specifically.
		if isUniqueViolation(err) {
			httpapi.Error(w, http.StatusConflict, "email already in use")
			return
		}
		httpapi.Error(w, http.StatusBadRequest, "could not create employee")
		return
	}
	// Step 4: 201 Created with the saved employee (now including its new id).
	httpapi.JSON(w, http.StatusCreated, dto.FromEmployee(emp))
}

// UpdateEmployee handles PATCH /employees/{id}: a partial update. The client
// sends only the fields it wants to change, so we load the current row first and
// overlay just the provided fields — this is the "read-modify-write" pattern.
// Admin-only.
func (h *Handlers) UpdateEmployee(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpapi.Error(w, http.StatusNotFound, "not found")
		return
	}
	existing, err := h.q.GetEmployee(r.Context(), id)
	if err != nil {
		httpapi.Error(w, http.StatusNotFound, "not found")
		return
	}
	// Partial update: start from the current row, overlay provided fields.
	var in dto.EmployeeInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpapi.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	params := db.UpdateEmployeeParams{
		ID: id, Name: existing.Name, Email: existing.Email, Phone: existing.Phone,
		Department: existing.Department, Title: existing.Title, ManagerID: existing.ManagerID,
		StartDate: existing.StartDate, BaseSalary: existing.BaseSalary, Role: existing.Role,
		Status: existing.Status,
	}
	// Overlay only the fields the client actually sent. NOTE: the "!= empty"
	// test means a field cannot be cleared to its zero value (e.g. you can't
	// blank a phone) — an empty value looks the same as "not provided". If
	// clearing fields is ever needed, switch those inputs to pointers like
	// ManagerID below, where nil vs. non-nil distinguishes absent from empty.
	if in.Name != "" {
		params.Name = in.Name
	}
	if in.Email != "" {
		params.Email = in.Email
	}
	if in.Phone != "" {
		params.Phone = in.Phone
	}
	if in.Department != "" {
		params.Department = in.Department
	}
	if in.Title != "" {
		params.Title = in.Title
	}
	if in.BaseSalary != 0 {
		params.BaseSalary = in.BaseSalary
	}
	if in.Role != "" {
		params.Role = in.Role
	}
	if in.StartDate != "" {
		sd, err := time.Parse(dto.DateFmt, in.StartDate)
		if err != nil {
			httpapi.Error(w, http.StatusBadRequest, "invalid startDate")
			return
		}
		params.StartDate = sd
	}
	if in.ManagerID != nil {
		mgr, err := parseManager(in.ManagerID)
		if err != nil {
			httpapi.Error(w, http.StatusBadRequest, "invalid managerId")
			return
		}
		params.ManagerID = mgr
	}
	emp, err := h.q.UpdateEmployee(r.Context(), params)
	if err != nil {
		if isUniqueViolation(err) {
			httpapi.Error(w, http.StatusConflict, "email already in use")
			return
		}
		httpapi.Error(w, http.StatusBadRequest, "could not update employee")
		return
	}
	httpapi.JSON(w, http.StatusOK, dto.FromEmployee(emp))
}

// DeactivateEmployee handles POST /employees/{id}/deactivate. This is a "soft
// delete": rather than removing the row (which would orphan the employee's
// payroll, leave, and attendance history), it flips their status to "Inactive"
// so they drop out of active lists while the historical records stay intact.
// Admin-only.
func (h *Handlers) DeactivateEmployee(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpapi.Error(w, http.StatusNotFound, "not found")
		return
	}
	emp, err := h.q.DeactivateEmployee(r.Context(), id)
	if err != nil {
		httpapi.Error(w, http.StatusNotFound, "not found")
		return
	}
	httpapi.JSON(w, http.StatusOK, dto.FromEmployee(emp))
}

// parseManager converts the optional managerId string from the request into the
// *uuid.UUID the DB expects. A nil or empty input means "no manager" and yields
// a nil UUID (not an error); a present-but-malformed value returns an error.
func parseManager(s *string) (*uuid.UUID, error) {
	if s == nil || *s == "" {
		return nil, nil
	}
	id, err := uuid.Parse(*s)
	if err != nil {
		return nil, err
	}
	return &id, nil
}
