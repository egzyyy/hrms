package handlers

import (
	"encoding/json"
	"net/http"

	"hrms/backend/internal/auth"
	"hrms/backend/internal/dto"
	"hrms/backend/internal/httpapi"
)

func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpapi.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	row, err := h.q.GetAuthByEmail(r.Context(), body.Email)
	if err != nil || !auth.CheckPassword(row.PasswordHash, body.Password) {
		httpapi.Error(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}
	token, err := auth.IssueToken(h.secret, row.ID.String(), row.Role, row.EmployeeID.String(), row.EmployeeName, row.Email, tokenTTL)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not issue token")
		return
	}
	httpapi.JSON(w, http.StatusOK, dto.LoginResponse{
		Token: token, Email: row.Email, Role: row.Role,
		EmployeeID: row.EmployeeID.String(), Name: row.EmployeeName,
	})
}
