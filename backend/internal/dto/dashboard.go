package dto

import "hrms/backend/internal/db"

type Holiday struct {
	Date    string `json:"date"`
	Label   string `json:"label"`
	Weekday string `json:"weekday"`
}

func FromHoliday(h db.Holiday) Holiday {
	return Holiday{Date: h.Date.Format(DateFmt), Label: h.Label, Weekday: h.Weekday}
}

type ActivityItem struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	When string `json:"when"`
}

type DeptCount struct {
	Department string `json:"department"`
	Count      int    `json:"count"`
}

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

type OnboardingCount struct {
	Done  int `json:"done"`
	Total int `json:"total"`
}

type SelfDashboardData struct {
	Name         string             `json:"name"`
	Today        string             `json:"today"`
	Attendance   AttendanceToday    `json:"attendance"`
	LeaveBalances []SelfLeaveBalance `json:"leaveBalances"`
	Onboarding   OnboardingCount    `json:"onboarding"`
	RecentLeave  []LeaveRequest     `json:"recentLeave"`
	Holidays     []Holiday          `json:"holidays"`
}
