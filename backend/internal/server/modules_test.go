package server_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func decodeList(t *testing.T, resp *http.Response) []map[string]any {
	t.Helper()
	defer resp.Body.Close()
	var out []map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&out))
	return out
}

func employeeIDByEmail(t *testing.T, srv, adminTok, email string) string {
	t.Helper()
	list := decodeList(t, authGet(t, srv+"/api/employees", adminTok))
	for _, e := range list {
		if e["email"] == email {
			return e["id"].(string)
		}
	}
	t.Fatalf("no employee %s", email)
	return ""
}

// --- Attendance ---

func TestAttendance_CheckInFlow(t *testing.T) {
	srv := newTestServer(t)
	emp := login(t, srv.URL, "employee@hrms.demo", "employee123")

	in := authReq(t, http.MethodPost, srv.URL+"/api/me/attendance/check-in", emp, "")
	defer in.Body.Close()
	require.Equal(t, http.StatusOK, in.StatusCode)
	var today map[string]any
	require.NoError(t, json.NewDecoder(in.Body).Decode(&today))
	require.NotNil(t, today["checkedInAt"])

	month := authGet(t, srv.URL+"/api/me/attendance/month", emp)
	days := decodeList(t, month)
	require.NotEmpty(t, days)
}

func TestAttendance_AdminTodayAndRBAC(t *testing.T) {
	srv := newTestServer(t)
	admin := login(t, srv.URL, "admin@hrms.demo", "admin123")
	rows := decodeList(t, authGet(t, srv.URL+"/api/attendance/today", admin))
	require.Len(t, rows, 48) // one row per active employee
	present := 0
	for _, r := range rows {
		if r["status"] == "Present" {
			present++
		}
	}
	require.Equal(t, 44, present) // 48 minus the 4 out-today

	emp := login(t, srv.URL, "employee@hrms.demo", "employee123")
	forbidden := authGet(t, srv.URL+"/api/attendance/today", emp)
	defer forbidden.Body.Close()
	require.Equal(t, http.StatusForbidden, forbidden.StatusCode)
}

// --- Payroll ---

func TestPayroll_DraftHistoryRun(t *testing.T) {
	srv := newTestServer(t)
	admin := login(t, srv.URL, "admin@hrms.demo", "admin123")

	draft := authGet(t, srv.URL+"/api/payroll/draft?period=2026-07", admin)
	defer draft.Body.Close()
	var d map[string]any
	require.NoError(t, json.NewDecoder(draft.Body).Decode(&d))
	require.Equal(t, false, d["alreadyRun"])
	require.Len(t, d["rows"].([]any), 48)

	// Seeded June run is in history.
	hist := decodeList(t, authGet(t, srv.URL+"/api/payroll", admin))
	require.NotEmpty(t, hist)

	// Run July.
	run := authReq(t, http.MethodPost, srv.URL+"/api/payroll/run", admin, `{"period":"2026-07"}`)
	defer run.Body.Close()
	require.Equal(t, http.StatusOK, run.StatusCode)

	// Duplicate guard.
	dup := authReq(t, http.MethodPost, srv.URL+"/api/payroll/run", admin, `{"period":"2026-07"}`)
	defer dup.Body.Close()
	require.Equal(t, http.StatusBadRequest, dup.StatusCode)
	var errBody map[string]any
	require.NoError(t, json.NewDecoder(dup.Body).Decode(&errBody))
	require.Equal(t, "Payroll already run for this period", errBody["error"])
}

func TestPayroll_MyPayslips(t *testing.T) {
	srv := newTestServer(t)
	emp := login(t, srv.URL, "employee@hrms.demo", "employee123")
	slips := decodeList(t, authGet(t, srv.URL+"/api/me/payslips", emp))
	require.Len(t, slips, 1) // seeded June payslip
	require.Equal(t, "2026-06", slips[0]["period"])
	require.Equal(t, slips[0]["basePay"].(float64)+slips[0]["allowances"].(float64), slips[0]["gross"])
}

// --- Onboarding ---

func TestOnboarding_NewHiresAndToggle(t *testing.T) {
	srv := newTestServer(t)
	admin := login(t, srv.URL, "admin@hrms.demo", "admin123")
	hires := decodeList(t, authGet(t, srv.URL+"/api/onboarding", admin))
	require.NotEmpty(t, hires)

	emp := login(t, srv.URL, "employee@hrms.demo", "employee123")
	selfID := employeeIDByEmail(t, srv.URL, admin, "employee@hrms.demo")
	tasks := decodeList(t, authGet(t, srv.URL+"/api/employees/"+selfID+"/onboarding", emp))
	require.NotEmpty(t, tasks)
	taskID := tasks[0]["id"].(string)
	before := tasks[0]["done"].(bool)

	tog := authReq(t, http.MethodPost, srv.URL+"/api/onboarding/tasks/"+taskID+"/toggle", emp, "")
	defer tog.Body.Close()
	require.Equal(t, http.StatusOK, tog.StatusCode)
	var toggled map[string]any
	require.NoError(t, json.NewDecoder(tog.Body).Decode(&toggled))
	require.Equal(t, !before, toggled["done"])
}

// --- Reviews ---

func TestReviews_Flow(t *testing.T) {
	srv := newTestServer(t)
	admin := login(t, srv.URL, "admin@hrms.demo", "admin123")
	mgr := login(t, srv.URL, "manager@hrms.demo", "manager123")

	targets := decodeList(t, authGet(t, srv.URL+"/api/reviews/reviewer", mgr))
	require.NotEmpty(t, targets)

	// Manager creates a review for a report (Chloe).
	chloeID := employeeIDByEmail(t, srv.URL, admin, "employee@hrms.demo")
	body := `{"employeeId":"` + chloeID + `","cycle":"2026-H2","ratings":{"Quality":5,"Ownership":4},"strengths":"Great","improvements":"None","comments":"Excellent"}`
	created := authReq(t, http.MethodPost, srv.URL+"/api/reviews", mgr, body)
	defer created.Body.Close()
	require.Equal(t, http.StatusCreated, created.StatusCode)

	// Chloe sees her reviews and can acknowledge the latest.
	emp := login(t, srv.URL, "employee@hrms.demo", "employee123")
	revs := decodeList(t, authGet(t, srv.URL+"/api/employees/"+chloeID+"/reviews", emp))
	require.NotEmpty(t, revs)
	ackID := revs[0]["id"].(string)
	ack := authReq(t, http.MethodPost, srv.URL+"/api/reviews/"+ackID+"/acknowledge", emp, "")
	defer ack.Body.Close()
	require.Equal(t, http.StatusOK, ack.StatusCode)
	var acked map[string]any
	require.NoError(t, json.NewDecoder(ack.Body).Decode(&acked))
	require.Equal(t, "Acknowledged", acked["status"])
}

// --- Performance ---

func TestPerformance_ListAndGet(t *testing.T) {
	srv := newTestServer(t)
	admin := login(t, srv.URL, "admin@hrms.demo", "admin123")
	records := decodeList(t, authGet(t, srv.URL+"/api/performance", admin))
	require.Len(t, records, 48)
	// Sorted worst-first.
	require.LessOrEqual(t, records[0]["overallScore"].(float64), records[1]["overallScore"].(float64))

	id := records[0]["employeeId"].(string)
	detail := authGet(t, srv.URL+"/api/performance/"+id, admin)
	defer detail.Body.Close()
	require.Equal(t, http.StatusOK, detail.StatusCode)
	var d map[string]any
	require.NoError(t, json.NewDecoder(detail.Body).Decode(&d))
	require.NotEmpty(t, d["recommendation"])

	mgr := login(t, srv.URL, "manager@hrms.demo", "manager123")
	forbidden := authGet(t, srv.URL+"/api/performance", mgr)
	defer forbidden.Body.Close()
	require.Equal(t, http.StatusForbidden, forbidden.StatusCode)
}

// --- Dashboards & notifications ---

func TestDashboards(t *testing.T) {
	srv := newTestServer(t)
	admin := login(t, srv.URL, "admin@hrms.demo", "admin123")
	resp := authGet(t, srv.URL+"/api/dashboard/admin", admin)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var d map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&d))
	require.Equal(t, float64(48), d["totalEmployees"])
	require.Equal(t, float64(92), d["presentTodayPct"]) // 44/48 → 91.67 → 92

	emp := login(t, srv.URL, "employee@hrms.demo", "employee123")
	self := authGet(t, srv.URL+"/api/me/dashboard", emp)
	defer self.Body.Close()
	require.Equal(t, http.StatusOK, self.StatusCode)
	var s map[string]any
	require.NoError(t, json.NewDecoder(self.Body).Decode(&s))
	require.Equal(t, "Chloe Tan", s["name"])
}

func TestNotifications(t *testing.T) {
	srv := newTestServer(t)
	admin := login(t, srv.URL, "admin@hrms.demo", "admin123")
	adminNotes := decodeList(t, authGet(t, srv.URL+"/api/me/notifications", admin))
	var hasPayroll bool
	for _, n := range adminNotes {
		if n["id"] == "n-a3" {
			hasPayroll = true
		}
	}
	require.True(t, hasPayroll)

	emp := login(t, srv.URL, "employee@hrms.demo", "employee123")
	empNotes := decodeList(t, authGet(t, srv.URL+"/api/me/notifications", emp))
	require.NotNil(t, empNotes) // Chloe has a submitted review + past leave
}
