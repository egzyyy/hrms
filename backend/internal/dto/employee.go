// Package dto defines the Data Transfer Objects — the shapes the API sends to
// and receives from the frontend as JSON. They are deliberately SEPARATE from
// the db.* database structs so the two can change independently: the DB layer
// can rename a column or add an internal-only field without breaking the API,
// and the JSON the frontend sees stays stable. DTOs also control exactly what
// leaves the server (e.g. we never expose password hashes).
//
// The convention here:
//   - An output type (e.g. Employee) is what we send back, with `json:"..."`
//     tags fixing the exact field names the frontend expects.
//   - An "...Input" type (e.g. EmployeeInput) is what we accept in a request body.
//   - A "From..." function (e.g. FromEmployee) converts a db.* row into its DTO.
package dto

import (
	"hrms/backend/internal/db"
)

// DateFmt is the date layout used across the whole API: ISO "YYYY-MM-DD". In Go,
// date formats are written using this specific reference date (Jan 2 2006). Dates
// travel as strings in JSON, so every DTO formats/parses with this constant to
// stay consistent.
const DateFmt = "2006-01-02"

// Employee is the employee shape returned by the API. Note the differences from
// db.Employee: ids and dates are strings (JSON-friendly), and there is no
// attendance_rate — that internal field simply isn't part of the API contract.
type Employee struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Email      string  `json:"email"`
	Phone      string  `json:"phone"`
	Department string  `json:"department"`
	Title      string  `json:"title"`
	ManagerID  *string `json:"managerId"` // pointer so it can be null (no manager)
	StartDate  string  `json:"startDate"`
	Status     string  `json:"status"`
	BaseSalary int32   `json:"baseSalary"`
	Role       string  `json:"role"`
}

// EmployeeInput is the request body accepted when creating or updating an
// employee. It omits server-controlled fields like ID and Status, which the
// client must not set. ManagerID is a pointer so "absent" (nil) can be told
// apart from "set to empty".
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

// FromEmployee converts a database Employee row into the API DTO: stringifying
// the UUID and date, and turning the optional manager UUID into an optional
// string (nil stays nil so it serializes to JSON null).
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
