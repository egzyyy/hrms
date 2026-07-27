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

// isUniqueViolation reports whether err is a Postgres unique-constraint failure.
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func (h *Handlers) ListEmployees(w http.ResponseWriter, r *http.Request) {
	rows, err := h.q.ListEmployees(r.Context())
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not list employees")
		return
	}
	out := make([]dto.Employee, 0, len(rows))
	for _, e := range rows {
		out = append(out, dto.FromEmployee(e))
	}
	httpapi.JSON(w, http.StatusOK, out)
}

func (h *Handlers) GetEmployee(w http.ResponseWriter, r *http.Request) {
	caller, _ := httpapi.CallerFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpapi.Error(w, http.StatusNotFound, "not found")
		return
	}
	emp, err := h.q.GetEmployee(r.Context(), id)
	if err != nil {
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

func (h *Handlers) CreateEmployee(w http.ResponseWriter, r *http.Request) {
	var in dto.EmployeeInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpapi.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	mgr, err := parseManager(in.ManagerID)
	if err != nil {
		httpapi.Error(w, http.StatusBadRequest, "invalid managerId")
		return
	}
	sd, err := time.Parse(dto.DateFmt, in.StartDate)
	if err != nil {
		httpapi.Error(w, http.StatusBadRequest, "invalid startDate")
		return
	}
	emp, err := h.q.CreateEmployee(r.Context(), db.CreateEmployeeParams{
		Name: in.Name, Email: in.Email, Phone: in.Phone, Department: in.Department,
		Title: in.Title, ManagerID: mgr, StartDate: sd, BaseSalary: in.BaseSalary,
		Role: in.Role, AttendanceRate: 96,
	})
	if err != nil {
		if isUniqueViolation(err) {
			httpapi.Error(w, http.StatusConflict, "email already in use")
			return
		}
		httpapi.Error(w, http.StatusBadRequest, "could not create employee")
		return
	}
	httpapi.JSON(w, http.StatusCreated, dto.FromEmployee(emp))
}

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
