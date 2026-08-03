package dto

import "hrms/backend/internal/db"

// OnboardingTask is a single checklist item for a new hire.
type OnboardingTask struct {
	ID          string `json:"id"`
	EmployeeID  string `json:"employeeId"`
	TaskName    string `json:"taskName"`
	Description string `json:"description"`
	DueDate     string `json:"dueDate"`
	Done        bool   `json:"done"`
}

// FromOnboardingTask converts a DB onboarding_task row into its API DTO.
func FromOnboardingTask(t db.OnboardingTask) OnboardingTask {
	return OnboardingTask{
		ID: t.ID.String(), EmployeeID: t.EmployeeID.String(), TaskName: t.TaskName,
		Description: t.Description, DueDate: t.DueDate.Format(DateFmt), Done: t.Done,
	}
}

// OnboardingProgress is one new hire's rolled-up progress (done/total and a
// percentage) for the onboarding board.
type OnboardingProgress struct {
	EmployeeID string `json:"employeeId"`
	Name       string `json:"name"`
	Title      string `json:"title"`
	Done       int    `json:"done"`
	Total      int    `json:"total"`
	Pct        int    `json:"pct"`
}
