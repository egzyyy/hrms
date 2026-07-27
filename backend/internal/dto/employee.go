package dto

import (
	"hrms/backend/internal/db"
)

const DateFmt = "2006-01-02"

type Employee struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Email      string  `json:"email"`
	Phone      string  `json:"phone"`
	Department string  `json:"department"`
	Title      string  `json:"title"`
	ManagerID  *string `json:"managerId"`
	StartDate  string  `json:"startDate"`
	Status     string  `json:"status"`
	BaseSalary int32   `json:"baseSalary"`
	Role       string  `json:"role"`
}

type EmployeeInput struct {
	Name       string  `json:"name"`
	Email      string  `json:"email"`
	Phone      string  `json:"phone"`
	Department string  `json:"department"`
	Title      string  `json:"title"`
	ManagerID  *string `json:"managerId"`
	StartDate  string  `json:"startDate"`
	BaseSalary int32   `json:"baseSalary"`
	Role       string  `json:"role"`
}

func FromEmployee(e db.Employee) Employee {
	var mgr *string
	if e.ManagerID != nil {
		s := e.ManagerID.String()
		mgr = &s
	}
	return Employee{
		ID: e.ID.String(), Name: e.Name, Email: e.Email, Phone: e.Phone,
		Department: e.Department, Title: e.Title, ManagerID: mgr,
		StartDate: e.StartDate.Format(DateFmt), Status: e.Status,
		BaseSalary: e.BaseSalary, Role: e.Role,
	}
}
