package server_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func annualBalance(t *testing.T, srv, token string) map[string]any {
	t.Helper()
	resp := authGet(t, srv+"/api/me/leave/balances", token)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var balances []map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&balances))
	for _, b := range balances {
		if b["type"] == "Annual" {
			return b
		}
	}
	t.Fatal("no Annual balance")
	return nil
}

func TestLeave_MyBalances(t *testing.T) {
	srv := newTestServer(t)
	tok := login(t, srv.URL, "employee@hrms.demo", "employee123")
	b := annualBalance(t, srv.URL, tok)
	require.Equal(t, float64(16), b["entitlement"])
	require.Equal(t, float64(4), b["used"])
	require.Equal(t, float64(12), b["remaining"])
}

func TestLeave_RequestThenAppearsInMine(t *testing.T) {
	srv := newTestServer(t)
	tok := login(t, srv.URL, "employee@hrms.demo", "employee123")
	body := `{"type":"Annual","startDate":"2026-09-10","endDate":"2026-09-12","reason":"Trip"}`
	resp := authReq(t, http.MethodPost, srv.URL+"/api/leave", tok, body)
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	var created map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&created))
	require.Equal(t, float64(3), created["days"]) // inclusive
	require.Equal(t, "Pending", created["status"])

	list := authGet(t, srv.URL+"/api/me/leave", tok)
	defer list.Body.Close()
	var mine []map[string]any
	require.NoError(t, json.NewDecoder(list.Body).Decode(&mine))
	require.NotEmpty(t, mine)
}

func TestLeave_ApproveDeductsBalance(t *testing.T) {
	srv := newTestServer(t)
	mgr := login(t, srv.URL, "manager@hrms.demo", "manager123")

	// The manager's queue has exactly one pending request (Chloe's Annual, lr1).
	q := authGet(t, srv.URL+"/api/leave/approver", mgr)
	defer q.Body.Close()
	var reqs []map[string]any
	require.NoError(t, json.NewDecoder(q.Body).Decode(&reqs))
	var pendingID string
	for _, r := range reqs {
		if r["status"] == "Pending" {
			pendingID = r["id"].(string)
		}
	}
	require.NotEmpty(t, pendingID)

	// Chloe's Annual balance before approval: used 4.
	emp := login(t, srv.URL, "employee@hrms.demo", "employee123")
	before := annualBalance(t, srv.URL, emp)
	require.Equal(t, float64(4), before["used"])

	// Approve.
	ap := authReq(t, http.MethodPost, srv.URL+"/api/leave/"+pendingID+"/approve", mgr, "")
	defer ap.Body.Close()
	require.Equal(t, http.StatusOK, ap.StatusCode)
	var approved map[string]any
	require.NoError(t, json.NewDecoder(ap.Body).Decode(&approved))
	require.Equal(t, "Approved", approved["status"])

	// Balance now reflects the 3 approved days: used 7.
	after := annualBalance(t, srv.URL, emp)
	require.Equal(t, float64(7), after["used"])
	require.Equal(t, float64(9), after["remaining"])
}

func TestLeave_TeamRequestsForbiddenForEmployee(t *testing.T) {
	srv := newTestServer(t)
	emp := login(t, srv.URL, "employee@hrms.demo", "employee123")
	resp := authGet(t, srv.URL+"/api/leave/team", emp)
	defer resp.Body.Close()
	require.Equal(t, http.StatusForbidden, resp.StatusCode)
}

func TestLeave_ListAllAdminOnly(t *testing.T) {
	srv := newTestServer(t)
	admin := login(t, srv.URL, "admin@hrms.demo", "admin123")
	resp := authGet(t, srv.URL+"/api/leave", admin)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var all []map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&all))
	require.Len(t, all, 7)

	mgr := login(t, srv.URL, "manager@hrms.demo", "manager123")
	forbidden := authGet(t, srv.URL+"/api/leave", mgr)
	defer forbidden.Body.Close()
	require.Equal(t, http.StatusForbidden, forbidden.StatusCode)
}

func TestLeave_CancelOwnRequest(t *testing.T) {
	srv := newTestServer(t)
	tok := login(t, srv.URL, "employee@hrms.demo", "employee123")
	// Create then cancel.
	resp := authReq(t, http.MethodPost, srv.URL+"/api/leave", tok,
		`{"type":"Sick","startDate":"2026-10-01","endDate":"2026-10-01","reason":"Cold"}`)
	var created map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&created))
	resp.Body.Close()
	id := created["id"].(string)

	del := authReq(t, http.MethodDelete, srv.URL+"/api/leave/"+id, tok, "")
	defer del.Body.Close()
	require.Equal(t, http.StatusNoContent, del.StatusCode)
}

func TestPolicies_ListAndUpdate(t *testing.T) {
	srv := newTestServer(t)
	emp := login(t, srv.URL, "employee@hrms.demo", "employee123")
	list := authGet(t, srv.URL+"/api/policies", emp)
	defer list.Body.Close()
	require.Equal(t, http.StatusOK, list.StatusCode)
	var policies []map[string]any
	require.NoError(t, json.NewDecoder(list.Body).Decode(&policies))
	require.Len(t, policies, 3)

	// Employee cannot update.
	empUpd := authReq(t, http.MethodPatch, srv.URL+"/api/policies/Annual", emp, `{"entitlement":20}`)
	defer empUpd.Body.Close()
	require.Equal(t, http.StatusForbidden, empUpd.StatusCode)

	// Admin can.
	admin := login(t, srv.URL, "admin@hrms.demo", "admin123")
	adminUpd := authReq(t, http.MethodPatch, srv.URL+"/api/policies/Annual", admin, `{"entitlement":20}`)
	defer adminUpd.Body.Close()
	require.Equal(t, http.StatusOK, adminUpd.StatusCode)
	var updated map[string]any
	require.NoError(t, json.NewDecoder(adminUpd.Body).Decode(&updated))
	require.Equal(t, float64(20), updated["entitlement"])
}

func TestTeam_MembersScoped(t *testing.T) {
	srv := newTestServer(t)
	mgr := login(t, srv.URL, "manager@hrms.demo", "manager123")
	resp := authGet(t, srv.URL+"/api/team", mgr)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var team []map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&team))
	require.NotEmpty(t, team)

	// Employee has no team-management access.
	emp := login(t, srv.URL, "employee@hrms.demo", "employee123")
	forbidden := authGet(t, srv.URL+"/api/team", emp)
	defer forbidden.Body.Close()
	require.Equal(t, http.StatusForbidden, forbidden.StatusCode)
}
