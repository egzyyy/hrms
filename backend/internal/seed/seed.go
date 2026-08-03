// Package seed populates the database with the demo dataset.
package seed

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"hrms/backend/internal/auth"
	"hrms/backend/internal/db"
)

// allowance/deductions mirror the payroll figures in the service package so the
// seeded payslips match what a real payroll run would produce.
const allowance = 500

func deductions(base int32) int32 {
	return int32(math.Round(float64(base) * 0.11))
}

// demoAccount is a login we create so the app can be tried immediately. empKey
// links the account to a seeded employee by its temporary key (see keyToID).
type demoAccount struct {
	email, password, role, empKey string
}

// Run wipes the dataset and inserts the demo data. It is idempotent: running it
// again produces the same result because it TRUNCATEs (empties) every table
// first, so there are never duplicates. tz defines which calendar day counts as
// "today" when seeding today's attendance.
func Run(ctx context.Context, pool *pgxpool.Pool, tz *time.Location) error {
	// Empty all tables and reset identity counters. CASCADE also clears any rows
	// that reference these via foreign keys, so order doesn't matter here.
	if _, err := pool.Exec(ctx, `TRUNCATE users, employees, leave_requests, leave_balances, leave_policies,
		reviews, holidays, attendance, payroll_runs, payslips, onboarding_tasks, activity RESTART IDENTITY CASCADE`); err != nil {
		return err
	}
	q := db.New(pool)
	start := time.Date(2023, 1, 15, 0, 0, 0, 0, time.UTC)

	// The real database assigns each employee a random UUID, but the seed data
	// refers to people by stable keys ("e1".."e48") — e.g. "this employee's
	// manager is e2". keyToID remembers the UUID each key got, so later inserts
	// can resolve those references. insert() is a local helper that creates one
	// employee, wiring up the manager from a key and recording the new UUID.
	keyToID := map[string]uuid.UUID{}
	insert := func(key, name, email, phone, dept, title, mgrKey string, salary, rate int32, role string, sd time.Time) error {
		var mgr *uuid.UUID
		if mgrKey != "" {
			id := keyToID[mgrKey]
			mgr = &id
		}
		emp, err := q.CreateEmployee(ctx, db.CreateEmployeeParams{
			Name: name, Email: email, Phone: phone, Department: dept, Title: title,
			ManagerID: mgr, StartDate: sd, BaseSalary: salary, Role: role, AttendanceRate: rate,
		})
		if err != nil {
			return fmt.Errorf("insert %s: %w", key, err)
		}
		keyToID[key] = emp.ID
		return nil
	}

	rate := func(key string) int32 {
		switch key {
		case "e4":
			return 66
		case "e10":
			return 74
		case "e5":
			return 83
		case "e20":
			return 88
		case "e3":
			return 97
		default:
			return 96
		}
	}

	// Six explicit employees (managers first so their IDs exist for reports).
	explicit := []struct {
		key, name, email, phone, dept, title, mgr, role string
		salary                                          int32
		sd                                              time.Time
	}{
		{"e1", "Aisha Rahman", "admin@hrms.demo", "011-1000", "HR", "HR Admin", "", "admin", 8000, time.Date(2022, 1, 10, 0, 0, 0, 0, time.UTC)},
		{"e2", "Ben Carter", "manager@hrms.demo", "011-1001", "Engineering", "Engineering Manager", "e1", "manager", 9000, time.Date(2022, 3, 1, 0, 0, 0, 0, time.UTC)},
		{"e3", "Chloe Tan", "employee@hrms.demo", "011-1002", "Engineering", "Software Engineer", "e2", "employee", 6000, time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC)},
		{"e4", "Daniel Lee", "daniel@hrms.demo", "011-1003", "Engineering", "Software Engineer", "e2", "employee", 6200, time.Date(2023, 9, 1, 0, 0, 0, 0, time.UTC)},
		{"e5", "Elena Gomez", "elena@hrms.demo", "011-1004", "Sales", "Sales Rep", "e1", "employee", 5500, time.Date(2023, 2, 20, 0, 0, 0, 0, time.UTC)},
		{"e6", "Farid Hassan", "farid@hrms.demo", "011-1005", "Sales", "Sales Rep", "e1", "employee", 5500, time.Date(2025, 5, 5, 0, 0, 0, 0, time.UTC)},
	}
	for _, e := range explicit {
		if err := insert(e.key, e.name, e.email, e.phone, e.dept, e.title, e.mgr, e.salary, rate(e.key), e.role, e.sd); err != nil {
			return err
		}
	}

	// Generated employees to hit headcounts: Engineering 18, Sales 12, Finance 10, HR 8 (48 total).
	first := []string{"Aaron", "Bella", "Caleb", "Dina", "Ethan", "Fiona", "Gabriel", "Hana", "Ian", "Jasmine", "Kevin", "Lena", "Marcus", "Nadia", "Omar", "Priya", "Quinn", "Rania", "Sam", "Tina", "Umar", "Vera", "Wei", "Xin", "Yusuf", "Zara", "Adam", "Bea", "Carl", "Dea", "Eli", "Faye", "Gio", "Huda", "Ivan", "Joy", "Kai", "Lia", "Milo", "Noor", "Otis", "Pia"}
	last := []string{"Ng", "Lim", "Wong", "Ali", "Kaur", "Singh", "Rao", "Chen", "Kim", "Park", "Yap", "Ong", "Goh", "Rahim", "Aziz", "Das", "Roy", "Sim", "Teo", "Loh"}
	plan := []struct {
		dept, mgr, title string
		add              int
		salary           int32
	}{
		{"Engineering", "e2", "Software Engineer", 15, 6300},
		{"Sales", "e1", "Sales Rep", 10, 5600},
		{"Finance", "e1", "Accountant", 10, 6100},
		{"HR", "e1", "HR Generalist", 7, 5900},
	}
	n := 7
	nameIdx := 0
	for _, p := range plan {
		for i := 0; i < p.add; i++ {
			fn := first[nameIdx%len(first)]
			ln := last[(nameIdx*3)%len(last)]
			nameIdx++
			key := fmt.Sprintf("e%d", n)
			email := fmt.Sprintf("%s.%s@hrms.demo", strings.ToLower(fn), strings.ToLower(ln))
			phone := fmt.Sprintf("011-1%03d", n)
			if err := insert(key, fn+" "+ln, email, phone, p.dept, p.title, p.mgr, p.salary, rate(key), "employee", start); err != nil {
				return err
			}
			n++
		}
	}

	// Demo user accounts (bcrypt-hashed passwords).
	accounts := []demoAccount{
		{"admin@hrms.demo", "admin123", "admin", "e1"},
		{"manager@hrms.demo", "manager123", "manager", "e2"},
		{"employee@hrms.demo", "employee123", "employee", "e3"},
	}
	for _, a := range accounts {
		hash, err := auth.HashPassword(a.password)
		if err != nil {
			return err
		}
		if _, err := q.CreateUser(ctx, db.CreateUserParams{
			Email: a.email, PasswordHash: hash, Role: a.role, EmployeeID: keyToID[a.empKey],
		}); err != nil {
			return err
		}
	}

	// Leave policies (company-wide entitlements).
	for _, p := range []struct {
		typ         string
		entitlement int32
	}{{"Annual", 16}, {"Sick", 10}, {"Unpaid", 0}} {
		if _, err := q.UpsertLeavePolicy(ctx, db.UpsertLeavePolicyParams{Type: p.typ, Entitlement: p.entitlement}); err != nil {
			return err
		}
	}

	// Leave balances: every employee gets the standard entitlements.
	for _, id := range keyToID {
		for _, b := range []struct {
			typ               string
			entitlement, used int32
		}{{"Annual", 16, 4}, {"Sick", 10, 2}, {"Unpaid", 0, 0}} {
			if err := q.UpsertLeaveBalance(ctx, db.UpsertLeaveBalanceParams{
				EmployeeID: id, Type: b.typ, Entitlement: b.entitlement, Used: b.used,
			}); err != nil {
				return err
			}
		}
	}

	// Seeded leave requests in mixed states (mirrors the frontend seed).
	reqs := []struct {
		empKey, typ, start, end          string
		days                             int32
		reason, status, apprKey, applied string
	}{
		{"e3", "Annual", "2026-08-03", "2026-08-05", 3, "Family trip", "Pending", "e2", "2026-07-20"},
		{"e4", "Sick", "2026-07-10", "2026-07-10", 1, "Flu", "Approved", "e2", "2026-07-09"},
		{"e5", "Annual", "2026-07-28", "2026-07-30", 3, "Personal", "Pending", "e1", "2026-07-22"},
		{"e8", "Annual", "2026-08-01", "2026-08-01", 1, "Errand", "Pending", "e1", "2026-07-23"},
		{"e20", "Sick", "2026-08-04", "2026-08-06", 3, "Medical", "Pending", "e1", "2026-07-24"},
		{"e3", "Sick", "2026-06-02", "2026-06-03", 2, "Cold", "Approved", "e2", "2026-06-01"},
		{"e3", "Annual", "2026-05-20", "2026-05-25", 6, "Vacation", "Approved", "e2", "2026-05-10"},
	}
	for _, rq := range reqs {
		apprID := keyToID[rq.apprKey]
		created, err := q.CreateLeaveRequest(ctx, db.CreateLeaveRequestParams{
			EmployeeID: keyToID[rq.empKey], Type: rq.typ,
			StartDate: mustDate(rq.start), EndDate: mustDate(rq.end), Days: rq.days,
			Reason: rq.reason, ApproverID: &apprID, AppliedOn: mustDate(rq.applied),
		})
		if err != nil {
			return err
		}
		if rq.status != "Pending" {
			if _, err := q.SetLeaveRequestStatus(ctx, db.SetLeaveRequestStatusParams{
				ID: created.ID, Status: rq.status, Note: nil,
			}); err != nil {
				return err
			}
		}
	}

	// Reviews (drive performance scoring; e4/e10 are the low performers).
	reviews := []struct {
		empKey, reviewerKey, cycle              string
		ratings                                 map[string]int
		strengths, improvements, comments       string
	}{
		{"e3", "e2", "2026-H1", map[string]int{"Quality": 4, "Communication": 4, "Ownership": 5}, "Reliable and thorough.", "Speak up more in planning.", "Strong half."},
		{"e4", "e2", "2026-H1", map[string]int{"Quality": 2, "Communication": 2, "Ownership": 3}, "Handles core tasks when present.", "Missed deadlines; needs to raise code quality and communicate blockers early.", "Performance below expectations this cycle — needs close support."},
		{"e10", "e2", "2026-H1", map[string]int{"Quality": 3, "Communication": 2, "Ownership": 3}, "Willing to learn.", "Attendance and responsiveness need to improve.", "Still ramping up; watch attendance."},
	}
	for _, rv := range reviews {
		ratings, err := json.Marshal(rv.ratings)
		if err != nil {
			return err
		}
		if _, err := q.CreateReview(ctx, db.CreateReviewParams{
			EmployeeID: keyToID[rv.empKey], ReviewerID: keyToID[rv.reviewerKey], Cycle: rv.cycle,
			Ratings: ratings, Strengths: rv.strengths, Improvements: rv.improvements, Comments: rv.comments,
		}); err != nil {
			return err
		}
	}

	// Holidays.
	for _, hd := range []struct{ date, label, weekday string }{
		{"2026-08-31", "National Day", "Monday"},
		{"2026-09-16", "Malaysia Day", "Wednesday"},
		{"2026-11-08", "Deepavali", "Sunday"},
		{"2026-12-25", "Christmas Day", "Friday"},
	} {
		if err := q.CreateHoliday(ctx, db.CreateHolidayParams{Date: mustDate(hd.date), Label: hd.label, Weekday: hd.weekday}); err != nil {
			return err
		}
	}

	// Payroll: the finalized June run plus a payslip per employee.
	var totalCost int64
	for _, id := range keyToID {
		emp, err := q.GetEmployee(ctx, id)
		if err != nil {
			return err
		}
		totalCost += int64(emp.BaseSalary) + allowance
	}
	run, err := q.CreatePayrollRun(ctx, db.CreatePayrollRunParams{
		Period: "2026-06", RunDate: mustDate("2026-06-28"), Headcount: int32(len(keyToID)), TotalCost: totalCost,
	})
	if err != nil {
		return err
	}
	for _, id := range keyToID {
		emp, err := q.GetEmployee(ctx, id)
		if err != nil {
			return err
		}
		ded := deductions(emp.BaseSalary)
		if err := q.CreatePayslip(ctx, db.CreatePayslipParams{
			RunID: run.ID, EmployeeID: id, BasePay: emp.BaseSalary, Allowances: allowance,
			Deductions: ded, NetPay: emp.BaseSalary + allowance - ded,
		}); err != nil {
			return err
		}
	}

	// Onboarding checklists (task_name, description) with per-employee done counts.
	template := [][2]string{
		{"Submit documents", "Upload ID and bank details"},
		{"Complete profile", "Fill personal info and emergency contact"},
		{"IT setup", "Collect laptop and set up accounts"},
		{"Security training", "Finish the security awareness module"},
		{"Meet the team", "Intro calls with the immediate team"},
		{"Benefits enrollment", "Choose health and retirement options"},
	}
	for _, ob := range []struct {
		empKey string
		done   int
	}{{"e2", 4}, {"e3", 4}, {"e6", 5}, {"e10", 2}, {"e25", 1}} {
		for i, tk := range template {
			if err := q.CreateOnboardingTask(ctx, db.CreateOnboardingTaskParams{
				EmployeeID: keyToID[ob.empKey], TaskName: tk[0], Description: tk[1],
				DueDate: mustDate("2026-08-15"), Done: i < ob.done,
			}); err != nil {
				return err
			}
		}
	}

	// Today's attendance: active employees except the out-today set get a check-in.
	outToday := map[string]bool{"e5": true, "e8": true, "e20": true, "e33": true}
	now := time.Now().In(tz)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	checkIn := "09:00"
	for key, id := range keyToID {
		if outToday[key] {
			continue
		}
		if err := q.SeedAttendance(ctx, db.SeedAttendanceParams{
			EmployeeID: id, Date: today, CheckIn: &checkIn, CheckOut: nil,
		}); err != nil {
			return err
		}
	}

	// Recent activity feed (admin dashboard).
	for i, ac := range []struct{ text, when string }{
		{"Chloe Tan's leave request was approved.", "10 mins ago"},
		{"New employee Farid Hassan onboarded.", "2 hours ago"},
		{"June payroll finalized.", "Yesterday, 4:30 PM"},
		{"Elena Gomez submitted a leave request.", "Yesterday, 11:02 AM"},
	} {
		if err := q.CreateActivity(ctx, db.CreateActivityParams{Text: ac.text, WhenLabel: ac.when, SortOrder: int32(i + 1)}); err != nil {
			return err
		}
	}

	return nil
}

// mustDate parses a "YYYY-MM-DD" string, ignoring the error. The "must" prefix
// is a Go convention for helpers that assume valid input: here every date is a
// hardcoded literal in this file, so a parse failure would be a typo caught in
// testing, not a runtime condition worth handling. Never use this on user input.
func mustDate(s string) time.Time {
	t, _ := time.Parse("2006-01-02", s)
	return t
}
