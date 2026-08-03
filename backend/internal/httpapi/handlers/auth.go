package handlers

import (
	"encoding/json"
	"net/http"

	"hrms/backend/internal/auth"
	"hrms/backend/internal/dto"
	"hrms/backend/internal/httpapi"
)

// Login handles POST /api/auth/login. It checks the email + password and, on
// success, returns a signed token the client stores and sends on every later
// request. This is the one endpoint that hands out tokens, so it must be public
// (it can't sit behind RequireAuth — you have no token yet).
func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	// Decode the credentials from the request body.
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpapi.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	// Look up the account and verify the password against its stored hash.
	// IMPORTANT: a missing user and a wrong password both return the SAME
	// "Invalid credentials" 401 — never reveal which emails exist, as that
	// helps attackers enumerate accounts.
	row, err := h.q.GetAuthByEmail(r.Context(), body.Email)
	if err != nil || !auth.CheckPassword(row.PasswordHash, body.Password) {
		httpapi.Error(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}
	// Credentials good: mint a token carrying the user's identity and role.
	token, err := auth.IssueToken(h.secret, row.ID.String(), row.Role, row.EmployeeID.String(), row.EmployeeName, row.Email, tokenTTL)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not issue token")
		return
	}
	// Return the token plus a few identity fields so the UI can render the
	// logged-in user without decoding the token itself.
	httpapi.JSON(w, http.StatusOK, dto.LoginResponse{
		Token: token, Email: row.Email, Role: row.Role,
		EmployeeID: row.EmployeeID.String(), Name: row.EmployeeName,
	})
}
