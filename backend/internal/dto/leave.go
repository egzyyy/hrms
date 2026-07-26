package dto

import "hrms/backend/internal/db"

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

type SelfLeaveBalance struct {
	Type        string `json:"type"`
	Entitlement int32  `json:"entitlement"`
	Used        int32  `json:"used"`
	Remaining   int32  `json:"remaining"`
}

type LeaveWithEmployee struct {
	Request      LeaveRequest `json:"request"`
	EmployeeName string       `json:"employeeName"`
	EmployeeDept string       `json:"employeeDept"`
}

type TeamLeaveItem struct {
	Request       LeaveRequest `json:"request"`
	EmployeeName  string       `json:"employeeName"`
	EmployeeDept  string       `json:"employeeDept"`
	Remaining     int32        `json:"remaining"`
	Entitlement   int32        `json:"entitlement"`
	ConflictCount int          `json:"conflictCount"`
}

type LeaveRequestInput struct {
	EmployeeID string `json:"employeeId"`
	Type       string `json:"type"`
	StartDate  string `json:"startDate"`
	EndDate    string `json:"endDate"`
	Reason     string `json:"reason"`
}

type LeavePolicy struct {
	Type        string `json:"type"`
	Entitlement int32  `json:"entitlement"`
}
