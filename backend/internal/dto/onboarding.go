package dto

import "hrms/backend/internal/db"

type OnboardingTask struct {
	ID          string `json:"id"`
	EmployeeID  string `json:"employeeId"`
	TaskName    string `json:"taskName"`
	Description string `json:"description"`
	DueDate     string `json:"dueDate"`
	Done        bool   `json:"done"`
}

func FromOnboardingTask(t db.OnboardingTask) OnboardingTask {
	return OnboardingTask{
		ID: t.ID.String(), EmployeeID: t.EmployeeID.String(), TaskName: t.TaskName,
		Description: t.Description, DueDate: t.DueDate.Format(DateFmt), Done: t.Done,
	}
}

type OnboardingProgress struct {
	EmployeeID string `json:"employeeId"`
	Name       string `json:"name"`
	Title      string `json:"title"`
	Done       int    `json:"done"`
	Total      int    `json:"total"`
	Pct        int    `json:"pct"`
}
