// Package seed populates the database with the demo dataset.
package seed

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"hrms/backend/internal/auth"
	"hrms/backend/internal/db"
)

type demoAccount struct {
	email, password, role, empKey string
}

// Run wipes employees/users and inserts the demo dataset. Idempotent.
func Run(ctx context.Context, pool *pgxpool.Pool) error {
	if _, err := pool.Exec(ctx, `TRUNCATE users, employees, leave_requests, leave_balances, leave_policies RESTART IDENTITY CASCADE`); err != nil {
		return err
	}
	q := db.New(pool)
	start := time.Date(2023, 1, 15, 0, 0, 0, 0, time.UTC)

	// keyToID maps the frontend seed key ("e1".."e48") to the real UUID.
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
	return nil
}

func mustDate(s string) time.Time {
	t, _ := time.Parse("2006-01-02", s)
	return t
}
