package dto

import "hrms/backend/internal/db"

// Holiday is a public/company holiday shown on the employee dashboard.
type Holiday struct {
	Date    string `json:"date"`
	Label   string `json:"label"`
	Weekday string `json:"weekday"`
}

// FromHoliday converts a DB holiday row into its API DTO.
func FromHoliday(h db.Holiday) Holiday {
	return Holiday{Date: h.Date.Format(DateFmt), Label: h.Label, Weekday: h.Weekday}
}

// ActivityItem is one entry in the admin dashboard's recent-activity feed.
type ActivityItem struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	When string `json:"when"`
}

// DeptCount is a headcount bucket: how many active employees are in a department.
type DeptCount struct {
	Department string `json:"department"`
	Count      int    `json:"count"`
}

// AdminDashboardData is the whole admin dashboard payload — several metrics
// combined so the page loads with a single request.
type AdminDashboardData struct {
	TotalEmployees   int                 `json:"totalEmployees"`
	PendingLeaveCount int                `json:"pendingLeaveCount"`
	PresentTodayPct  int                 `json:"presentTodayPct"`
	LastPayrollCost  int64               `json:"lastPayrollCost"`
	HeadcountByDept  []DeptCount         `json:"headcountByDept"`
	PendingLeave     []LeaveWithEmployee `json:"pendingLeave"`
	Onboarding       []OnboardingProgress `json:"onboarding"`
	RecentActivity   []ActivityItem      `json:"recentActivity"`
}

// OnboardingCount is the employee's own onboarding progress (done vs. total).
type OnboardingCount struct {
	Done  int `json:"done"`
	Total int `json:"total"`
}

// SelfDashboardData is the whole personal dashboard payload for one employee.
type SelfDashboardData struct {
	Name         string             `json:"name"`
	Today        string             `json:"today"`
	Attendance   AttendanceToday    `json:"attendance"`
	LeaveBalances []SelfLeaveBalance `json:"leaveBalances"`
	Onboarding   OnboardingCount    `json:"onboarding"`
	RecentLeave  []LeaveRequest     `json:"recentLeave"`
	Holidays     []Holiday          `json:"holidays"`
}
