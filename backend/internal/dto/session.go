package dto

// LoginResponse is the body of POST /api/auth/login. The frontend httpApi
// stores Token and returns the remaining fields as its Session.
type LoginResponse struct {
	Token      string `json:"token"`
	Email      string `json:"email"`
	Role       string `json:"role"`
	EmployeeID string `json:"employeeId"`
	Name       string `json:"name"`
}
