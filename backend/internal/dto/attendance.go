package dto

// AttendanceToday is a single employee's check-in/out state for the day.
type AttendanceToday struct {
	EmployeeID   string  `json:"employeeId"`
	CheckedInAt  *string `json:"checkedInAt"`
	CheckedOutAt *string `json:"checkedOutAt"`
}

// AttendanceRow is one row in the admin/team "today" attendance table.
type AttendanceRow struct {
	EmployeeID string  `json:"employeeId"`
	Name       string  `json:"name"`
	Department string  `json:"department"`
	Status     string  `json:"status"` // Present | Absent | On-leave
	CheckIn    *string `json:"checkIn"`
	CheckOut   *string `json:"checkOut"`
	Hours      float64 `json:"hours"`
}

// AttendanceDay is one calendar day in the "my month" view.
type AttendanceDay struct {
	Date   string  `json:"date"`
	Status string  `json:"status"` // Present | Absent | On-leave | Weekend
	Hours  float64 `json:"hours"`
}
