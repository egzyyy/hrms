package dto

import "hrms/backend/internal/db"

// LeaveRequest is the API shape of a single leave request. Note is a pointer with
// `omitempty` so it disappears from the JSON entirely when there's no note.
type LeaveRequest struct {
	ID         string  `json:"id"`
	EmployeeID string  `json:"employeeId"`
	Type       string  `json:"type"`
	StartDate  string  `json:"startDate"`
	EndDate    string  `json:"endDate"`
	Days       int32   `json:"days"`
	Reason     string  `json:"reason"`
	Status     string  `json:"status"`
	ApproverID *string `json:"approverId"`
	AppliedOn  string  `json:"appliedOn"`
	Note       *string `json:"note,omitempty"`
}

// FromLeaveRequest converts a DB leave row into its API DTO (UUIDs and dates to
// strings; optional approver UUID to an optional string).
func FromLeaveRequest(r db.LeaveRequest) LeaveRequest {
	var appr *string
	if r.ApproverID != nil {
		s := r.ApproverID.String()
		appr = &s
	}
	return LeaveRequest{
		ID: r.ID.String(), EmployeeID: r.EmployeeID.String(), Type: r.Type,
		StartDate: r.StartDate.Format(DateFmt), EndDate: r.EndDate.Format(DateFmt),
		Days: r.Days, Reason: r.Reason, Status: r.Status, ApproverID: appr,
		AppliedOn: r.AppliedOn.Format(DateFmt), Note: r.Note,
	}
}

// SelfLeaveBalance is one leave type's balance shown to the employee, with
// Remaining pre-computed by the server.
type SelfLeaveBalance struct {
	Type        string `json:"type"`
	Entitlement int32  `json:"entitlement"`
	Used        int32  `json:"used"`
	Remaining   int32  `json:"remaining"`
}

// LeaveWithEmployee pairs a request with its employee's name/department, for the
// admin views that list requests across many people.
type LeaveWithEmployee struct {
	Request      LeaveRequest `json:"request"`
	EmployeeName string       `json:"employeeName"`
	EmployeeDept string       `json:"employeeDept"`
}

// TeamLeaveItem is the approver's richer view: the request plus the employee's
// balance and how many teammates' leave overlaps it (ConflictCount).
type TeamLeaveItem struct {
	Request       LeaveRequest `json:"request"`
	EmployeeName  string       `json:"employeeName"`
	EmployeeDept  string       `json:"employeeDept"`
	Remaining     int32        `json:"remaining"`
	Entitlement   int32        `json:"entitlement"`
	ConflictCount int          `json:"conflictCount"`
}

// LeaveRequestInput is the request body for applying for leave. The server
// derives the rest (days, approver, status) rather than trusting the client.
type LeaveRequestInput struct {
	EmployeeID string `json:"employeeId"`
	Type       string `json:"type"`
	StartDate  string `json:"startDate"`
	EndDate    string `json:"endDate"`
	Reason     string `json:"reason"`
}

// LeavePolicy is a leave type's yearly entitlement (days).
type LeavePolicy struct {
	Type        string `json:"type"`
	Entitlement int32  `json:"entitlement"`
}
