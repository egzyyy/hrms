package handlers

import (
	"errors"
	"math"
	"net/http"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"

	"hrms/backend/internal/db"
	"hrms/backend/internal/dto"
	"hrms/backend/internal/httpapi"
)

// AdminDashboard handles GET /dashboard/admin: the org-wide overview. It gathers
// several independent metrics — headcount by department, % present today, pending
// leave, last payroll cost, onboarding progress, and recent activity — into one
// response so the front page needs a single request. Admin-only.
func (h *Handlers) AdminDashboard(w http.ResponseWriter, r *http.Request) {
	active, err := h.q.ListActiveEmployees(r.Context())
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load employees")
		return
	}

	// Headcount by department, most populous first.
	deptCounts := map[string]int{}
	for _, e := range active {
		deptCounts[e.Department]++
	}
	headcount := make([]dto.DeptCount, 0, len(deptCounts))
	for dept, count := range deptCounts {
		headcount = append(headcount, dto.DeptCount{Department: dept, Count: count})
	}
	sort.SliceStable(headcount, func(i, j int) bool { return headcount[i].Count > headcount[j].Count })

	// Present today %.
	byEmp, err := h.attendanceByDate(r)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load attendance")
		return
	}
	present := 0
	for _, e := range active {
		if _, ok := byEmp[e.ID]; ok {
			present++
		}
	}
	pct := 0
	if len(active) > 0 {
		pct = int(math.Round(float64(present) / float64(len(active)) * 100))
	}

	pendingCount, err := h.q.CountPendingLeave(r.Context())
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not count leave")
		return
	}
	pendingRows, err := h.q.ListPendingLeaveWithEmployee(r.Context())
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load pending leave")
		return
	}
	pending := make([]dto.LeaveWithEmployee, 0, 5)
	for i, row := range pendingRows {
		if i >= 5 {
			break
		}
		pending = append(pending, dto.LeaveWithEmployee{
			Request: dto.FromLeaveRequest(row.LeaveRequest), EmployeeName: row.EmployeeName, EmployeeDept: row.EmployeeDept,
		})
	}

	// Last payroll cost. No runs yet (ErrNoRows) is fine — leave it at 0; any
	// other error is a real failure.
	var lastCost int64
	if run, err := h.q.LastPayrollRun(r.Context()); err == nil {
		lastCost = run.TotalCost
	} else if !errors.Is(err, pgx.ErrNoRows) {
		httpapi.Error(w, http.StatusInternalServerError, "could not load payroll")
		return
	}

	onboarding, err := h.onboardingProgress(r)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load onboarding")
		return
	}

	activity, err := h.q.ListActivity(r.Context())
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load activity")
		return
	}
	recent := make([]dto.ActivityItem, 0, len(activity))
	for _, a := range activity {
		recent = append(recent, dto.ActivityItem{ID: a.ID.String(), Text: a.Text, When: a.WhenLabel})
	}

	httpapi.JSON(w, http.StatusOK, dto.AdminDashboardData{
		TotalEmployees: len(active), PendingLeaveCount: int(pendingCount), PresentTodayPct: pct,
		LastPayrollCost: lastCost, HeadcountByDept: headcount, PendingLeave: pending,
		Onboarding: onboarding, RecentActivity: recent,
	})
}

// SelfDashboard handles GET /me/dashboard: the personal home page for any logged-
// in employee. Like AdminDashboard it bundles several pieces (today's attendance,
// leave balances, onboarding progress, recent leave, upcoming holidays) into one
// response, but everything is scoped to the caller's own id from the token.
func (h *Handlers) SelfDashboard(w http.ResponseWriter, r *http.Request) {
	empID, ok := callerEmployeeID(r)
	if !ok {
		httpapi.Error(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	emp, err := h.q.GetEmployee(r.Context(), empID)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load employee")
		return
	}

	attendance := dto.AttendanceToday{EmployeeID: empID.String()}
	if row, err := h.q.GetAttendance(r.Context(), db.GetAttendanceParams{EmployeeID: empID, Date: h.today()}); err == nil {
		attendance = toAttendanceToday(empID, row)
	} else if !errors.Is(err, pgx.ErrNoRows) {
		httpapi.Error(w, http.StatusInternalServerError, "could not load attendance")
		return
	}

	balRows, err := h.q.MyLeaveBalances(r.Context(), empID)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load balances")
		return
	}

	tasks, err := h.q.ListOnboardingTasksByEmployee(r.Context(), empID)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load tasks")
		return
	}
	doneCount := 0
	for _, t := range tasks {
		if t.Done {
			doneCount++
		}
	}

	leaveRows, err := h.q.MyLeaveRequests(r.Context(), empID)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load leave")
		return
	}
	recentLeave := make([]dto.LeaveRequest, 0, 5)
	for i, lr := range leaveRows {
		if i >= 5 {
			break
		}
		recentLeave = append(recentLeave, dto.FromLeaveRequest(lr))
	}

	holidayRows, err := h.q.ListHolidays(r.Context())
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not load holidays")
		return
	}
	holidays := make([]dto.Holiday, 0, len(holidayRows))
	for _, hd := range holidayRows {
		holidays = append(holidays, dto.FromHoliday(hd))
	}

	httpapi.JSON(w, http.StatusOK, dto.SelfDashboardData{
		Name:          emp.Name,
		Today:         time.Now().In(h.tz).Format("Monday 2 Jan"),
		Attendance:    attendance,
		LeaveBalances: toSelfBalances(balRows),
		Onboarding:    dto.OnboardingCount{Done: doneCount, Total: len(tasks)},
		RecentLeave:   recentLeave,
		Holidays:      holidays,
	})
}
