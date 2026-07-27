package server_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHealth(t *testing.T) {
	srv := newTestServer(t)
	resp, err := http.Get(srv.URL + "/health")
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var body map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.Equal(t, "ok", body["status"])
}

func TestLeave_RejectsBadDates(t *testing.T) {
	srv := newTestServer(t)
	tok := login(t, srv.URL, "employee@hrms.demo", "employee123")
	// End before start.
	resp := authReq(t, http.MethodPost, srv.URL+"/api/leave", tok,
		`{"type":"Annual","startDate":"2026-09-10","endDate":"2026-09-05","reason":"x"}`)
	defer resp.Body.Close()
	require.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// Invalid type.
	bad := authReq(t, http.MethodPost, srv.URL+"/api/leave", tok,
		`{"type":"Vacation","startDate":"2026-09-10","endDate":"2026-09-12","reason":"x"}`)
	defer bad.Body.Close()
	require.Equal(t, http.StatusBadRequest, bad.StatusCode)
}

func TestLeave_CancelApprovedRestoresBalance(t *testing.T) {
	srv := newTestServer(t)
	mgr := login(t, srv.URL, "manager@hrms.demo", "manager123")
	emp := login(t, srv.URL, "employee@hrms.demo", "employee123")

	// Approve Chloe's pending Annual request (3 days): used 4 -> 7.
	q := authGet(t, srv.URL+"/api/leave/approver", mgr)
	var reqs []map[string]any
	require.NoError(t, json.NewDecoder(q.Body).Decode(&reqs))
	q.Body.Close()
	var id string
	for _, r := range reqs {
		if r["status"] == "Pending" {
			id = r["id"].(string)
		}
	}
	require.NotEmpty(t, id)
	authReq(t, http.MethodPost, srv.URL+"/api/leave/"+id+"/approve", mgr, "").Body.Close()
	require.Equal(t, float64(7), annualBalance(t, srv.URL, emp)["used"])

	// Employee cancels the approved request -> balance restored to 4.
	del := authReq(t, http.MethodDelete, srv.URL+"/api/leave/"+id, emp, "")
	defer del.Body.Close()
	require.Equal(t, http.StatusNoContent, del.StatusCode)
	require.Equal(t, float64(4), annualBalance(t, srv.URL, emp)["used"])
}

func TestEmployee_DuplicateEmailConflict(t *testing.T) {
	srv := newTestServer(t)
	admin := login(t, srv.URL, "admin@hrms.demo", "admin123")
	// admin@hrms.demo already exists.
	body := `{"name":"Dup","email":"admin@hrms.demo","phone":"011-0","department":"HR","title":"X","managerId":null,"startDate":"2026-07-01","baseSalary":5000,"role":"employee"}`
	resp := authReq(t, http.MethodPost, srv.URL+"/api/employees", admin, body)
	defer resp.Body.Close()
	require.Equal(t, http.StatusConflict, resp.StatusCode)
	var errBody map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&errBody))
	require.Equal(t, "email already in use", errBody["error"])
}
