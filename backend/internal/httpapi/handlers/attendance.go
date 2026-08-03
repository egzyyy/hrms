package handlers

import (
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hrms/backend/internal/db"
	"hrms/backend/internal/dto"
	"hrms/backend/internal/httpapi"
	"hrms/backend/internal/service"
)

// toAttendanceToday maps a DB attendance row to the DTO the frontend expects.
func toAttendanceToday(empID uuid.UUID, row db.Attendance) dto.AttendanceToday {
	return dto.AttendanceToday{EmployeeID: empID.String(), CheckedInAt: row.CheckIn, CheckedOutAt: row.CheckOut}
}

// MyAttendanceToday handles GET /me/attendance/today. "No row yet today" is a
// normal state (you haven't checked in), so ErrNoRows returns an empty record
// with 200 — not a 404. Only a real DB failure is an error here.
func (h *Handlers) MyAttendanceToday(w http.ResponseWriter, r *http.Request) {
	empID, ok := callerEmployeeID(r)
	if !ok {
		httpapi.Error(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	row, err := h.q.GetAttendance(r.Context(), db.GetAttendanceParams{EmployeeID: empID, Date: h.today()})
	if errors.Is(err, pgx.ErrNoRows) {
		httpapi.JSON(w, http.StatusOK, dto.AttendanceToday{EmployeeID: empID.String()})
		return
	}
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load attendance")
		return
	}
	httpapi.JSON(w, http.StatusOK, toAttendanceToday(empID, row))
}

// CheckIn handles POST /me/attendance/check-in: records the caller's check-in
// time ("HH:MM" in the app timezone) for today. The underlying query upserts, so
// the row is created on first check-in and updated on later calls.
func (h *Handlers) CheckIn(w http.ResponseWriter, r *http.Request) {
	empID, ok := callerEmployeeID(r)
	if !ok {
		httpapi.Error(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	hm := h.nowHM()
	row, err := h.q.CheckIn(r.Context(), db.CheckInParams{EmployeeID: empID, Date: h.today(), CheckIn: &hm})
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not check in")
		return
	}
	httpapi.JSON(w, http.StatusOK, toAttendanceToday(empID, row))
}

// CheckOut handles POST /me/attendance/check-out: records the caller's check-out
// time on today's attendance row.
func (h *Handlers) CheckOut(w http.ResponseWriter, r *http.Request) {
	empID, ok := callerEmployeeID(r)
	if !ok {
		httpapi.Error(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	hm := h.nowHM()
	row, err := h.q.CheckOut(r.Context(), db.CheckOutParams{EmployeeID: empID, Date: h.today(), CheckOut: &hm})
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not check out")
		return
	}
	httpapi.JSON(w, http.StatusOK, toAttendanceToday(empID, row))
}

// attendanceRows builds the per-employee status table shown to managers/admins.
// It takes a list of employees and a lookup of today's attendance keyed by
// employee id: if an employee has a row they're "Present" (with hours worked);
// if not, they're treated as "On-leave". Inactive employees are skipped.
// Shared by the org-wide and team-scoped list endpoints below.
func (h *Handlers) attendanceRows(list []db.Employee, byEmp map[uuid.UUID]db.Attendance) []dto.AttendanceRow {
	out := make([]dto.AttendanceRow, 0, len(list))
	for _, e := range list {
		if e.Status != "Active" {
			continue
		}
		row, present := byEmp[e.ID]
		ar := dto.AttendanceRow{EmployeeID: e.ID.String(), Name: e.Name, Department: e.Department}
		if present {
			ar.Status = "Present"
			ar.CheckIn = row.CheckIn
			ar.CheckOut = row.CheckOut
			ci, co := "", ""
			if row.CheckIn != nil {
				ci = *row.CheckIn
			}
			if row.CheckOut != nil {
				co = *row.CheckOut
			}
			ar.Hours = service.HoursBetween(ci, co)
		} else {
			ar.Status = "On-leave"
		}
		out = append(out, ar)
	}
	return out
}

// attendanceByDate loads today's attendance rows and indexes them by employee id
// so attendanceRows can look each employee up in O(1) instead of scanning a
// slice per employee.
func (h *Handlers) attendanceByDate(r *http.Request) (map[uuid.UUID]db.Attendance, error) {
	rows, err := h.q.ListAttendanceByDate(r.Context(), h.today())
	if err != nil {
		return nil, err
	}
	m := make(map[uuid.UUID]db.Attendance, len(rows))
	for _, row := range rows {
		m[row.EmployeeID] = row
	}
	return m, nil
}

// ListAttendanceToday handles GET /attendance/today: today's status for every
// active employee. Admin-only.
func (h *Handlers) ListAttendanceToday(w http.ResponseWriter, r *http.Request) {
	employees, err := h.q.ListActiveEmployees(r.Context())
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load employees")
		return
	}
	byEmp, err := h.attendanceByDate(r)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load attendance")
		return
	}
	httpapi.JSON(w, http.StatusOK, h.attendanceRows(employees, byEmp))
}

// ListAttendanceForTeam handles GET /attendance/team: same table as above but
// limited to the calling manager's direct reports.
func (h *Handlers) ListAttendanceForTeam(w http.ResponseWriter, r *http.Request) {
	empID, ok := callerEmployeeID(r)
	if !ok {
		httpapi.Error(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	team, err := h.q.ListEmployeesByManager(r.Context(), &empID)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load team")
		return
	}
	byEmp, err := h.attendanceByDate(r)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load attendance")
		return
	}
	httpapi.JSON(w, http.StatusOK, h.attendanceRows(team, byEmp))
}

// MyMonth handles GET /me/attendance/month: a calendar for the current month
// where each day is classified Weekend / On-leave / Present. It's synthesized
// (not read from stored attendance): weekends by weekday, "On-leave" by checking
// the day against the employee's approved leave, and everything else "Present".
func (h *Handlers) MyMonth(w http.ResponseWriter, r *http.Request) {
	empID, ok := callerEmployeeID(r)
	if !ok {
		httpapi.Error(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	approved, err := h.q.ListApprovedLeaveForEmployee(r.Context(), empID)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load leave")
		return
	}
	now := time.Now().In(h.tz)
	year, month := now.Year(), now.Month()
	var days []dto.AttendanceDay
	// Walk day 1, 2, 3... until the month rolls over — a simple way to cover
	// exactly the days in this month without hardcoding 28/29/30/31.
	for d := 1; ; d++ {
		day := time.Date(year, month, d, 0, 0, 0, 0, time.UTC)
		if day.Month() != month {
			break
		}
		entry := dto.AttendanceDay{Date: day.Format(dto.DateFmt)}
		switch {
		case day.Weekday() == time.Saturday || day.Weekday() == time.Sunday:
			entry.Status = "Weekend"
		case overlapsApproved(day, approved):
			entry.Status = "On-leave"
		default:
			entry.Status = "Present"
			entry.Hours = 8
		}
		days = append(days, entry)
	}
	httpapi.JSON(w, http.StatusOK, days)
}

// overlapsApproved reports whether a given day falls inside any approved leave
// range, marking that calendar day as "On-leave".
func overlapsApproved(day time.Time, approved []db.LeaveRequest) bool {
	for _, lr := range approved {
		if service.RangesOverlap(day, day, lr.StartDate, lr.EndDate) {
			return true
		}
	}
	return false
}
