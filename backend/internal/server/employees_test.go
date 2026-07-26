package server_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func login(t *testing.T, baseURL, email, password string) string {
	t.Helper()
	resp, err := http.Post(baseURL+"/api/auth/login", "application/json",
		strings.NewReader(`{"email":"`+email+`","password":"`+password+`"}`))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var body map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	return body["token"].(string)
}

func authGet(t *testing.T, url, token string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

func TestListEmployees_AdminSeesAll(t *testing.T) {
	srv := newTestServer(t)
	token := login(t, srv.URL, "admin@hrms.demo", "admin123")
	resp := authGet(t, srv.URL+"/api/employees", token)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var list []map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&list))
	require.Len(t, list, 48)
}

func TestListEmployees_EmployeeForbidden(t *testing.T) {
	srv := newTestServer(t)
	token := login(t, srv.URL, "employee@hrms.demo", "employee123")
	resp := authGet(t, srv.URL+"/api/employees", token)
	defer resp.Body.Close()
	require.Equal(t, http.StatusForbidden, resp.StatusCode)
}

func TestCreateEmployee_Admin(t *testing.T) {
	srv := newTestServer(t)
	token := login(t, srv.URL, "admin@hrms.demo", "admin123")
	body := `{"name":"New Hire","email":"new.hire@hrms.demo","phone":"011-9999","department":"Finance","title":"Accountant","managerId":null,"startDate":"2026-07-01","baseSalary":6100,"role":"employee"}`
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/employees", bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	var created map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&created))
	require.Equal(t, "New Hire", created["name"])
	require.Equal(t, "Active", created["status"])
	require.Equal(t, "2026-07-01", created["startDate"])
}

func TestGetEmployee_EmployeeSelfOnly(t *testing.T) {
	srv := newTestServer(t)
	adminTok := login(t, srv.URL, "admin@hrms.demo", "admin123")
	resp := authGet(t, srv.URL+"/api/employees", adminTok)
	defer resp.Body.Close()
	var list []map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&list))

	var selfID, otherID string
	for _, e := range list {
		if e["email"] == "employee@hrms.demo" {
			selfID = e["id"].(string)
		} else if e["email"] == "admin@hrms.demo" {
			otherID = e["id"].(string)
		}
	}
	require.NotEmpty(t, selfID)
	require.NotEmpty(t, otherID)

	empTok := login(t, srv.URL, "employee@hrms.demo", "employee123")
	selfResp := authGet(t, srv.URL+"/api/employees/"+selfID, empTok)
	defer selfResp.Body.Close()
	require.Equal(t, http.StatusOK, selfResp.StatusCode)

	otherResp := authGet(t, srv.URL+"/api/employees/"+otherID, empTok)
	defer otherResp.Body.Close()
	require.Equal(t, http.StatusForbidden, otherResp.StatusCode)
}

func TestGetEmployee_ManagerReport(t *testing.T) {
	srv := newTestServer(t)
	adminTok := login(t, srv.URL, "admin@hrms.demo", "admin123")
	resp := authGet(t, srv.URL+"/api/employees", adminTok)
	defer resp.Body.Close()
	var list []map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&list))

	// Chloe (employee@) reports to Ben (manager@) in the seed.
	var reportID string
	for _, e := range list {
		if e["email"] == "employee@hrms.demo" {
			reportID = e["id"].(string)
		}
	}
	require.NotEmpty(t, reportID)

	mgrTok := login(t, srv.URL, "manager@hrms.demo", "manager123")
	r := authGet(t, srv.URL+"/api/employees/"+reportID, mgrTok)
	defer r.Body.Close()
	require.Equal(t, http.StatusOK, r.StatusCode)
}
