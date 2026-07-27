# HRMS Backend — Foundation Slice Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a proven Go backend skeleton — config, Postgres pool, migrations, auth (login/JWT/bcrypt/RBAC middleware), seed, and the Employees module end-to-end — with integration tests on ephemeral Postgres.

**Architecture:** A standalone chi REST API under `/api`. Requests decode → handler → sqlc query (no service layer for this CRUD slice). Auth is a bcrypt+JWT login issuing a token; `RequireAuth`/`RequireRole` middleware plus in-handler ownership checks are the security boundary. Migrations are embedded (golang-migrate + `io/fs`) so both the app and tests apply the same schema. Integration tests spin ephemeral Postgres via testcontainers-go.

**Tech Stack:** Go 1.26 · chi v5 · pgx v5 (pgxpool) · sqlc (pgx/v5) · golang-migrate v4 · golang-jwt v5 · bcrypt (`golang.org/x/crypto`) · google/uuid · testcontainers-go · testify.

## Global Constraints

- Module path: `hrms/backend`. All internal imports are `hrms/backend/internal/...`.
- All work happens under the `backend/` directory (sibling of `frontend/`).
- JSON response shape is the contract: **camelCase keys, dates as `YYYY-MM-DD` strings**. DTO structs (not sqlc rows) are what handlers serialize.
- IDs are UUIDs serialized as strings.
- Config from env only: `DATABASE_URL`, `JWT_SECRET`, `PORT` (default `8080`), `APP_TZ` (default `Asia/Kuala_Lumpur`).
- Actor-scoped ids come from the JWT, never the path/body (the `/me` rule). For this slice that governs `GET /employees/{id}` (admin any / manager own-report / employee self).
- Demo accounts and passwords (seeded, bcrypt-hashed): `admin@hrms.demo`/`admin123`, `manager@hrms.demo`/`manager123`, `employee@hrms.demo`/`employee123`.
- Spec of record: `docs/superpowers/specs/2026-07-26-hrms-backend-design.md`. Contract of record: `frontend/src/lib/api/types.ts`.
- Every task ends CI-green (`go build ./...`, `go vet ./...`, `go test ./...` from `backend/`).
- Integration tests require Docker running locally (Docker Desktop on the dev machine; Docker is preinstalled on the GitHub `ubuntu-latest` runner).

---

### Task 1: Module scaffold + config

**Files:**
- Create: `backend/go.mod`
- Create: `backend/internal/config/config.go`
- Test: `backend/internal/config/config_test.go`
- Create: `backend/.env.example`
- Create: `backend/docker-compose.yml`
- Create: `backend/.gitignore`

**Interfaces:**
- Produces: `config.Config{ DatabaseURL, JWTSecret, Port, AppTZ string }` and `config.Load() (Config, error)`.

- [ ] **Step 1: Initialize the module and add dependencies**

Run from `backend/`:

```bash
go mod init hrms/backend
go get github.com/go-chi/chi/v5
go get github.com/jackc/pgx/v5
go get github.com/golang-jwt/jwt/v5
go get golang.org/x/crypto/bcrypt
go get github.com/google/uuid
go get github.com/golang-migrate/migrate/v4
go get github.com/testcontainers/testcontainers-go
go get github.com/testcontainers/testcontainers-go/modules/postgres
go get github.com/stretchr/testify
```

- [ ] **Step 2: Write the failing config test**

`backend/internal/config/config_test.go`:

```go
package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoad_Defaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("JWT_SECRET", "s")
	c, err := Load()
	require.NoError(t, err)
	require.Equal(t, "postgres://x", c.DatabaseURL)
	require.Equal(t, "s", c.JWTSecret)
	require.Equal(t, "8080", c.Port)
	require.Equal(t, "Asia/Kuala_Lumpur", c.AppTZ)
}

func TestLoad_MissingDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("JWT_SECRET", "s")
	_, err := Load()
	require.Error(t, err)
}

func TestLoad_OverridesPortAndTZ(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("JWT_SECRET", "s")
	t.Setenv("PORT", "9090")
	t.Setenv("APP_TZ", "UTC")
	c, err := Load()
	require.NoError(t, err)
	require.Equal(t, "9090", c.Port)
	require.Equal(t, "UTC", c.AppTZ)
}
```

- [ ] **Step 3: Run test to verify it fails**

Run: `go test ./internal/config/...`
Expected: FAIL — `Load` / `Config` undefined (build error).

- [ ] **Step 4: Write the config implementation**

`backend/internal/config/config.go`:

```go
package config

import (
	"errors"
	"os"
)

type Config struct {
	DatabaseURL string
	JWTSecret   string
	Port        string
	AppTZ       string
}

func Load() (Config, error) {
	c := Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		Port:        envOr("PORT", "8080"),
		AppTZ:       envOr("APP_TZ", "Asia/Kuala_Lumpur"),
	}
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL is required")
	}
	if c.JWTSecret == "" {
		return c, errors.New("JWT_SECRET is required")
	}
	return c, nil
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
```

- [ ] **Step 5: Run test to verify it passes**

Run: `go test ./internal/config/...`
Expected: PASS (3 tests).

- [ ] **Step 6: Add dev-support files**

`backend/.env.example`:

```
DATABASE_URL=postgres://hrms:hrms@localhost:5432/hrms?sslmode=disable
JWT_SECRET=dev-secret-change-me
PORT=8080
APP_TZ=Asia/Kuala_Lumpur
# Seeded demo accounts (email / password):
#   admin@hrms.demo / admin123
#   manager@hrms.demo / manager123
#   employee@hrms.demo / employee123
```

`backend/docker-compose.yml`:

```yaml
services:
  db:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: hrms
      POSTGRES_PASSWORD: hrms
      POSTGRES_DB: hrms
    ports:
      - "5432:5432"
    volumes:
      - hrms_pgdata:/var/lib/postgresql/data

volumes:
  hrms_pgdata: {}
```

`backend/.gitignore`:

```
/server
*.exe
.env
```

- [ ] **Step 7: Commit**

```bash
git add backend/go.mod backend/go.sum backend/internal/config backend/.env.example backend/docker-compose.yml backend/.gitignore
git commit -m "feat(backend): module scaffold, config loader, dev compose"
```

---

### Task 2: Initial migration (users + employees) + migrate runner

**Files:**
- Create: `backend/migrations/0001_init.up.sql`
- Create: `backend/migrations/0001_init.down.sql`
- Create: `backend/migrations/embed.go`
- Create: `backend/internal/db/migrate.go`
- Create: `backend/cmd/migrate/main.go`

**Interfaces:**
- Consumes: `config.Load` (Task 1).
- Produces: `db.Migrate(databaseURL string) error` — applies all embedded up-migrations idempotently. `migrations.FS embed.FS` holding the `.sql` files.

- [ ] **Step 1: Write the up migration**

`backend/migrations/0001_init.up.sql`:

```sql
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE employees (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name            text NOT NULL,
    email           text NOT NULL UNIQUE,
    phone           text NOT NULL,
    department      text NOT NULL,
    title           text NOT NULL,
    manager_id      uuid REFERENCES employees(id),
    start_date      date NOT NULL,
    status          text NOT NULL DEFAULT 'Active',
    base_salary     integer NOT NULL,
    role            text NOT NULL,
    attendance_rate integer NOT NULL DEFAULT 96
);

CREATE TABLE users (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email         text NOT NULL UNIQUE,
    password_hash text NOT NULL,
    role          text NOT NULL,
    employee_id   uuid NOT NULL REFERENCES employees(id)
);
```

- [ ] **Step 2: Write the down migration**

`backend/migrations/0001_init.down.sql`:

```sql
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS employees;
```

- [ ] **Step 3: Embed the migrations**

`backend/migrations/embed.go`:

```go
// Package migrations holds golang-migrate SQL files, embedded for the app and tests.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
```

- [ ] **Step 4: Write the migrate runner**

`backend/internal/db/migrate.go`:

```go
package db

import (
	"errors"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	"hrms/backend/migrations"
)

// Migrate applies all embedded up-migrations. It is safe to call repeatedly.
func Migrate(databaseURL string) error {
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return err
	}
	// The pgx/v5 migrate driver is registered under the "pgx5" scheme.
	dbURL := "pgx5://" + strings.TrimPrefix(strings.TrimPrefix(databaseURL, "postgres://"), "postgresql://")
	m, err := migrate.NewWithSourceInstance("iofs", src, dbURL)
	if err != nil {
		return err
	}
	defer m.Close()
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	return nil
}
```

- [ ] **Step 5: Write the migrate command**

`backend/cmd/migrate/main.go`:

```go
package main

import (
	"log"

	"hrms/backend/internal/config"
	"hrms/backend/internal/db"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if err := db.Migrate(cfg.DatabaseURL); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	log.Println("migrations applied")
}
```

- [ ] **Step 6: Verify it builds**

Run: `go build ./...`
Expected: builds with no errors. (Behavior is exercised by the integration test in Task 3.)

- [ ] **Step 7: Commit**

```bash
git add backend/migrations backend/internal/db/migrate.go backend/cmd/migrate backend/go.mod backend/go.sum
git commit -m "feat(backend): initial schema (users+employees) and embedded migrate runner"
```

---

### Task 3: testcontainers helper + migration integration test

**Files:**
- Create: `backend/internal/testsupport/postgres.go`
- Test: `backend/internal/db/migrate_test.go`

**Interfaces:**
- Consumes: `db.Migrate` (Task 2).
- Produces: `testsupport.StartPostgres(t *testing.T) (databaseURL string)` — starts an ephemeral Postgres, registers cleanup, returns its connection string.

- [ ] **Step 1: Write the testcontainers helper**

`backend/internal/testsupport/postgres.go`:

```go
// Package testsupport provides shared helpers for integration tests.
package testsupport

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

// StartPostgres launches an ephemeral Postgres container and returns its
// connection string. The container is terminated when the test finishes.
func StartPostgres(t *testing.T) string {
	t.Helper()
	ctx := context.Background()
	container, err := postgres.Run(ctx, "postgres:16-alpine",
		postgres.WithDatabase("hrms"),
		postgres.WithUsername("hrms"),
		postgres.WithPassword("hrms"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second),
		),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = container.Terminate(ctx) })

	url, err := container.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)
	return url
}
```

- [ ] **Step 2: Write the failing migration test**

`backend/internal/db/migrate_test.go`:

```go
package db_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"hrms/backend/internal/db"
	"hrms/backend/internal/testsupport"
)

func TestMigrate_CreatesTables(t *testing.T) {
	url := testsupport.StartPostgres(t)
	require.NoError(t, db.Migrate(url))

	conn, err := pgx.Connect(context.Background(), url)
	require.NoError(t, err)
	defer conn.Close(context.Background())

	for _, table := range []string{"employees", "users"} {
		var exists bool
		err := conn.QueryRow(context.Background(),
			`SELECT EXISTS (SELECT FROM information_schema.tables WHERE table_name = $1)`, table,
		).Scan(&exists)
		require.NoError(t, err)
		require.True(t, exists, "table %s should exist", table)
	}
}
```

- [ ] **Step 3: Run test to verify it fails, then passes**

Run: `go test ./internal/db/... -run TestMigrate -v`
Expected: on first run it may fail only if the helper/imports are wrong; once compiling it should PASS (migration creates both tables). If it fails, the failure is real — debug the migration, not the test.

- [ ] **Step 4: Commit**

```bash
git add backend/internal/testsupport backend/internal/db/migrate_test.go backend/go.mod backend/go.sum
git commit -m "test(backend): testcontainers helper + migration integration test"
```

---

### Task 4: pgx pool + sqlc queries (users + employees)

**Files:**
- Create: `backend/internal/db/pool.go`
- Create: `backend/sqlc.yaml`
- Create: `backend/queries/employees.sql`
- Create: `backend/queries/users.sql`
- Generated (by sqlc): `backend/internal/db/db.go`, `backend/internal/db/models.go`, `backend/internal/db/employees.sql.go`, `backend/internal/db/users.sql.go`
- Test: `backend/internal/db/queries_test.go`

**Interfaces:**
- Consumes: `db.Migrate`, `testsupport.StartPostgres`.
- Produces:
  - `db.NewPool(ctx context.Context, url string) (*pgxpool.Pool, error)`
  - sqlc-generated `db.New(pool) *db.Queries` with methods: `ListEmployees(ctx) ([]Employee, error)`, `GetEmployee(ctx, uuid.UUID) (Employee, error)`, `CreateEmployee(ctx, CreateEmployeeParams) (Employee, error)`, `UpdateEmployee(ctx, UpdateEmployeeParams) (Employee, error)`, `DeactivateEmployee(ctx, uuid.UUID) (Employee, error)`, `GetAuthByEmail(ctx, string) (GetAuthByEmailRow, error)`, `CreateUser(ctx, CreateUserParams) (User, error)`.
  - Generated `db.Employee` struct fields: `ID uuid.UUID`, `Name/Email/Phone/Department/Title/Status/Role string`, `ManagerID *uuid.UUID`, `StartDate time.Time`, `BaseSalary int32`, `AttendanceRate int32`.

- [ ] **Step 1: Write the pgx pool constructor**

`backend/internal/db/pool.go`:

```go
package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPool(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}
```

- [ ] **Step 2: Write the sqlc config**

`backend/sqlc.yaml`:

```yaml
version: "2"
sql:
  - engine: "postgresql"
    schema: "migrations"
    queries: "queries"
    gen:
      go:
        package: "db"
        out: "internal/db"
        sql_package: "pgx/v5"
        emit_pointers_for_null_types: true
        overrides:
          - db_type: "uuid"
            go_type: "github.com/google/uuid.UUID"
          - db_type: "uuid"
            nullable: true
            go_type:
              import: "github.com/google/uuid"
              type: "UUID"
              pointer: true
          - db_type: "date"
            go_type: "time.Time"
          - db_type: "pg_catalog.timestamptz"
            go_type: "time.Time"
```

- [ ] **Step 3: Write the query files**

`backend/queries/employees.sql`:

```sql
-- name: ListEmployees :many
SELECT * FROM employees ORDER BY name;

-- name: GetEmployee :one
SELECT * FROM employees WHERE id = $1;

-- name: CreateEmployee :one
INSERT INTO employees (name, email, phone, department, title, manager_id, start_date, base_salary, role, attendance_rate)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;

-- name: UpdateEmployee :one
UPDATE employees
SET name = $2, email = $3, phone = $4, department = $5, title = $6,
    manager_id = $7, start_date = $8, base_salary = $9, role = $10, status = $11
WHERE id = $1
RETURNING *;

-- name: DeactivateEmployee :one
UPDATE employees SET status = 'Inactive' WHERE id = $1 RETURNING *;
```

`backend/queries/users.sql`:

```sql
-- name: GetAuthByEmail :one
SELECT u.id, u.email, u.password_hash, u.role, u.employee_id, e.name AS employee_name
FROM users u
JOIN employees e ON e.id = u.employee_id
WHERE u.email = $1;

-- name: CreateUser :one
INSERT INTO users (email, password_hash, role, employee_id)
VALUES ($1, $2, $3, $4)
RETURNING *;
```

- [ ] **Step 4: Install sqlc and generate**

Run from `backend/`:

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
sqlc generate
```

Expected: creates `internal/db/db.go`, `models.go`, `employees.sql.go`, `users.sql.go` with no errors. Then `go build ./...` compiles. If a type override errors, the fix is in `sqlc.yaml` overrides — adjust and regenerate; do not hand-edit generated files.

- [ ] **Step 5: Write the failing queries integration test**

`backend/internal/db/queries_test.go`:

```go
package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"hrms/backend/internal/db"
	"hrms/backend/internal/testsupport"
)

func TestCreateAndListEmployees(t *testing.T) {
	ctx := context.Background()
	url := testsupport.StartPostgres(t)
	require.NoError(t, db.Migrate(url))

	pool, err := db.NewPool(ctx, url)
	require.NoError(t, err)
	defer pool.Close()

	q := db.New(pool)
	created, err := q.CreateEmployee(ctx, db.CreateEmployeeParams{
		Name:           "Test Person",
		Email:          "test@hrms.demo",
		Phone:          "011-0000",
		Department:     "Engineering",
		Title:          "Engineer",
		ManagerID:      nil,
		StartDate:      time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		BaseSalary:     6000,
		Role:           "employee",
		AttendanceRate: 96,
	})
	require.NoError(t, err)
	require.NotEqual(t, "00000000-0000-0000-0000-000000000000", created.ID.String())

	list, err := q.ListEmployees(ctx)
	require.NoError(t, err)
	require.Len(t, list, 1)
	require.Equal(t, "Test Person", list[0].Name)

	got, err := q.GetEmployee(ctx, created.ID)
	require.NoError(t, err)
	require.Equal(t, "test@hrms.demo", got.Email)
}
```

- [ ] **Step 6: Run test to verify it passes**

Run: `go test ./internal/db/... -run TestCreateAndListEmployees -v`
Expected: PASS.

- [ ] **Step 7: Commit**

```bash
git add backend/internal/db backend/sqlc.yaml backend/queries backend/go.mod backend/go.sum
git commit -m "feat(backend): pgx pool + sqlc queries for users and employees"
```

---

### Task 5: Seed (demo users + 48 employees)

**Files:**
- Create: `backend/internal/seed/seed.go`
- Create: `backend/cmd/seed/main.go`
- Test: `backend/internal/seed/seed_test.go`

**Interfaces:**
- Consumes: `db.New`, `auth.HashPassword` (defined in Task 6 — **this task depends on Task 6 for `auth.HashPassword`; implement Task 6 first, then Task 5**).
- Produces: `seed.Run(ctx context.Context, pool *pgxpool.Pool) error` — truncates then inserts the 3 demo users + 48 employees, wiring manager relationships. Idempotent (truncates first).

> **Ordering note:** Task 6 (password hashing) has no dependencies and is needed here. Do Task 6 before Task 5. It is listed after only because auth is conceptually its own group; the executor should pull it forward.

- [ ] **Step 1: Write the seed function**

`backend/internal/seed/seed.go`:

```go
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
	if _, err := pool.Exec(ctx, `TRUNCATE users, employees RESTART IDENTITY CASCADE`); err != nil {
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
	return nil
}
```

- [ ] **Step 2: Write the seed command**

`backend/cmd/seed/main.go`:

```go
package main

import (
	"context"
	"log"

	"hrms/backend/internal/config"
	"hrms/backend/internal/db"
	"hrms/backend/internal/seed"
)

func main() {
	ctx := context.Background()
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if err := db.Migrate(cfg.DatabaseURL); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err := seed.Run(ctx, pool); err != nil {
		log.Fatalf("seed: %v", err)
	}
	log.Println("seed complete")
}
```

- [ ] **Step 3: Write the failing seed integration test**

`backend/internal/seed/seed_test.go`:

```go
package seed_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"hrms/backend/internal/db"
	"hrms/backend/internal/seed"
	"hrms/backend/internal/testsupport"
)

func TestSeed_PopulatesRoster(t *testing.T) {
	ctx := context.Background()
	url := testsupport.StartPostgres(t)
	require.NoError(t, db.Migrate(url))
	pool, err := db.NewPool(ctx, url)
	require.NoError(t, err)
	defer pool.Close()

	require.NoError(t, seed.Run(ctx, pool))

	q := db.New(pool)
	employees, err := q.ListEmployees(ctx)
	require.NoError(t, err)
	require.Len(t, employees, 48)

	auth, err := q.GetAuthByEmail(ctx, "admin@hrms.demo")
	require.NoError(t, err)
	require.Equal(t, "admin", auth.Role)
	require.Equal(t, "Aisha Rahman", auth.EmployeeName)

	// Idempotent: a second run still yields 48, not 96.
	require.NoError(t, seed.Run(ctx, pool))
	again, err := q.ListEmployees(ctx)
	require.NoError(t, err)
	require.Len(t, again, 48)
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/seed/... -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/seed backend/cmd/seed
git commit -m "feat(backend): seed demo users and 48-employee roster"
```

---

### Task 6: Auth — password hashing

**Files:**
- Create: `backend/internal/auth/password.go`
- Test: `backend/internal/auth/password_test.go`

**Interfaces:**
- Produces: `auth.HashPassword(plain string) (string, error)`, `auth.CheckPassword(hash, plain string) bool`.

- [ ] **Step 1: Write the failing test**

`backend/internal/auth/password_test.go`:

```go
package auth

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("admin123")
	require.NoError(t, err)
	require.NotEqual(t, "admin123", hash)
	require.True(t, CheckPassword(hash, "admin123"))
	require.False(t, CheckPassword(hash, "wrong"))
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/auth/... -run TestHashAndCheckPassword`
Expected: FAIL — undefined `HashPassword`/`CheckPassword`.

- [ ] **Step 3: Write the implementation**

`backend/internal/auth/password.go`:

```go
package auth

import "golang.org/x/crypto/bcrypt"

func HashPassword(plain string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	return string(b), err
}

func CheckPassword(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/auth/... -run TestHashAndCheckPassword -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/auth/password.go backend/internal/auth/password_test.go
git commit -m "feat(backend): bcrypt password hashing"
```

---

### Task 7: Auth — JWT issue/verify

**Files:**
- Create: `backend/internal/auth/jwt.go`
- Test: `backend/internal/auth/jwt_test.go`

**Interfaces:**
- Produces:
  - `auth.Claims` struct with fields `Role, EmployeeID, Name, Email string` embedding `jwt.RegisteredClaims`.
  - `auth.IssueToken(secret, userID, role, employeeID, name, email string, ttl time.Duration) (string, error)`.
  - `auth.ParseToken(secret, tokenStr string) (*Claims, error)`.

- [ ] **Step 1: Write the failing test**

`backend/internal/auth/jwt_test.go`:

```go
package auth

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestIssueAndParseToken(t *testing.T) {
	tok, err := IssueToken("secret", "u1", "admin", "e1", "Aisha", "admin@hrms.demo", time.Hour)
	require.NoError(t, err)

	claims, err := ParseToken("secret", tok)
	require.NoError(t, err)
	require.Equal(t, "u1", claims.Subject)
	require.Equal(t, "admin", claims.Role)
	require.Equal(t, "e1", claims.EmployeeID)
	require.Equal(t, "Aisha", claims.Name)
}

func TestParseToken_WrongSecret(t *testing.T) {
	tok, err := IssueToken("secret", "u1", "admin", "e1", "Aisha", "a@b.c", time.Hour)
	require.NoError(t, err)
	_, err = ParseToken("other-secret", tok)
	require.Error(t, err)
}

func TestParseToken_Expired(t *testing.T) {
	tok, err := IssueToken("secret", "u1", "admin", "e1", "Aisha", "a@b.c", -time.Hour)
	require.NoError(t, err)
	_, err = ParseToken("secret", tok)
	require.Error(t, err)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/auth/... -run TestIssueAndParseToken`
Expected: FAIL — undefined identifiers.

- [ ] **Step 3: Write the implementation**

`backend/internal/auth/jwt.go`:

```go
package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	Role       string `json:"role"`
	EmployeeID string `json:"employeeId"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	jwt.RegisteredClaims
}

func IssueToken(secret, userID, role, employeeID, name, email string, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := Claims{
		Role:       role,
		EmployeeID: employeeID,
		Name:       name,
		Email:      email,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

func ParseToken(secret, tokenStr string) (*Claims, error) {
	claims := &Claims{}
	_, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	return claims, nil
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/auth/... -v`
Expected: PASS (all auth tests).

- [ ] **Step 5: Commit**

```bash
git add backend/internal/auth/jwt.go backend/internal/auth/jwt_test.go
git commit -m "feat(backend): JWT issue and verify"
```

---

### Task 8: HTTP foundation — respond helpers + auth middleware

**Files:**
- Create: `backend/internal/httpapi/respond.go`
- Create: `backend/internal/httpapi/middleware.go`
- Test: `backend/internal/httpapi/middleware_test.go`

**Interfaces:**
- Consumes: `auth.ParseToken` (Task 7).
- Produces (package `httpapi`):
  - `JSON(w http.ResponseWriter, status int, v any)`; `Error(w http.ResponseWriter, status int, msg string)`.
  - `Caller struct { UserID, Role, EmployeeID, Name, Email string }`.
  - `RequireAuth(secret string) func(http.Handler) http.Handler`.
  - `RequireRole(roles ...string) func(http.Handler) http.Handler`.
  - `CallerFrom(ctx context.Context) (Caller, bool)`.

> **Import-cycle note:** middleware lives in `httpapi` (not `auth`) so `httpapi` can depend on `auth` one-directionally. Handlers (Task 9+) import `httpapi`; the router (Task 9) lives in a separate `server` package that imports both. Nothing imports the router.

- [ ] **Step 1: Write the respond helpers**

`backend/internal/httpapi/respond.go`:

```go
package httpapi

import (
	"encoding/json"
	"net/http"
)

func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func Error(w http.ResponseWriter, status int, msg string) {
	JSON(w, status, map[string]string{"error": msg})
}
```

- [ ] **Step 2: Write the middleware**

`backend/internal/httpapi/middleware.go`:

```go
package httpapi

import (
	"context"
	"net/http"
	"strings"

	"hrms/backend/internal/auth"
)

type Caller struct {
	UserID     string
	Role       string
	EmployeeID string
	Name       string
	Email      string
}

type ctxKey int

const callerKey ctxKey = 0

func RequireAuth(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok {
				Error(w, http.StatusUnauthorized, "missing bearer token")
				return
			}
			claims, err := auth.ParseToken(secret, token)
			if err != nil {
				Error(w, http.StatusUnauthorized, "invalid token")
				return
			}
			c := Caller{
				UserID: claims.Subject, Role: claims.Role, EmployeeID: claims.EmployeeID,
				Name: claims.Name, Email: claims.Email,
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), callerKey, c)))
		})
	}
}

func RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, ok := CallerFrom(r.Context())
			if !ok {
				Error(w, http.StatusUnauthorized, "not authenticated")
				return
			}
			for _, role := range roles {
				if c.Role == role {
					next.ServeHTTP(w, r)
					return
				}
			}
			Error(w, http.StatusForbidden, "forbidden")
		})
	}
}

func CallerFrom(ctx context.Context) (Caller, bool) {
	c, ok := ctx.Value(callerKey).(Caller)
	return c, ok
}
```

- [ ] **Step 3: Write the failing middleware test**

`backend/internal/httpapi/middleware_test.go`:

```go
package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"hrms/backend/internal/auth"
	"hrms/backend/internal/httpapi"
)

func protected(secret string, roles ...string) http.Handler {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, _ := httpapi.CallerFrom(r.Context())
		httpapi.JSON(w, http.StatusOK, map[string]string{"employeeId": c.EmployeeID})
	})
	return httpapi.RequireAuth(secret)(httpapi.RequireRole(roles...)(h))
}

func TestRequireAuth_NoToken(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	protected("s", "admin").ServeHTTP(rec, req)
	require.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestRequireRole_WrongRole(t *testing.T) {
	tok, _ := auth.IssueToken("s", "u1", "employee", "e3", "Chloe", "e@x", time.Hour)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	protected("s", "admin").ServeHTTP(rec, req)
	require.Equal(t, http.StatusForbidden, rec.Code)
}

func TestRequireRole_Allowed(t *testing.T) {
	tok, _ := auth.IssueToken("s", "u1", "admin", "e1", "Aisha", "a@x", time.Hour)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	protected("s", "admin").ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), "e1")
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/httpapi/... -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/httpapi/respond.go backend/internal/httpapi/middleware.go backend/internal/httpapi/middleware_test.go
git commit -m "feat(backend): JSON helpers + RequireAuth/RequireRole middleware"
```

---

### Task 9: Login handler + router skeleton

**Files:**
- Create: `backend/internal/dto/session.go`
- Create: `backend/internal/httpapi/handlers/handlers.go`
- Create: `backend/internal/httpapi/handlers/auth.go`
- Create: `backend/internal/server/router.go`
- Test: `backend/internal/server/auth_test.go`

**Interfaces:**
- Consumes: `db.New`, `db.GetAuthByEmail`, `auth.CheckPassword`, `auth.IssueToken`, `httpapi.JSON/Error`, `seed.Run` (tests).
- Produces:
  - `dto.LoginResponse{ Token, Email, Role, EmployeeID, Name string }` (all `json` camelCase).
  - `handlers.Handlers` struct + `handlers.New(q *db.Queries, secret string) *Handlers`.
  - `(*Handlers).Login(w, r)`.
  - `server.NewRouter(pool *pgxpool.Pool, secret string) *chi.Mux`.

- [ ] **Step 1: Write the session DTO**

`backend/internal/dto/session.go`:

```go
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
```

- [ ] **Step 2: Write the handlers base**

`backend/internal/httpapi/handlers/handlers.go`:

```go
package handlers

import (
	"time"

	"hrms/backend/internal/db"
)

const tokenTTL = 24 * time.Hour

type Handlers struct {
	q      *db.Queries
	secret string
}

func New(q *db.Queries, secret string) *Handlers {
	return &Handlers{q: q, secret: secret}
}
```

- [ ] **Step 3: Write the login handler**

`backend/internal/httpapi/handlers/auth.go`:

```go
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
```

- [ ] **Step 4: Write the router skeleton**

`backend/internal/server/router.go`:

```go
package server

import (
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"hrms/backend/internal/db"
	"hrms/backend/internal/httpapi/handlers"
)

func NewRouter(pool *pgxpool.Pool, secret string) *chi.Mux {
	q := db.New(pool)
	h := handlers.New(q, secret)

	r := chi.NewRouter()
	r.Use(chimw.Recoverer)
	r.Route("/api", func(r chi.Router) {
		r.Post("/auth/login", h.Login)
	})
	return r
}
```

- [ ] **Step 5: Write the failing login integration test**

`backend/internal/server/auth_test.go`:

```go
package server_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"hrms/backend/internal/db"
	"hrms/backend/internal/seed"
	"hrms/backend/internal/server"
	"hrms/backend/internal/testsupport"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	ctx := context.Background()
	url := testsupport.StartPostgres(t)
	require.NoError(t, db.Migrate(url))
	pool, err := db.NewPool(ctx, url)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	require.NoError(t, seed.Run(ctx, pool))

	srv := httptest.NewServer(server.NewRouter(pool, "test-secret"))
	t.Cleanup(srv.Close)
	return srv
}

func TestLogin_Success(t *testing.T) {
	srv := newTestServer(t)
	resp, err := http.Post(srv.URL+"/api/auth/login", "application/json",
		strings.NewReader(`{"email":"admin@hrms.demo","password":"admin123"}`))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var body map[string]any
	require.NoError(t, decodeJSON(resp, &body))
	require.NotEmpty(t, body["token"])
	require.Equal(t, "admin", body["role"])
	require.Equal(t, "Aisha Rahman", body["name"])
}

func TestLogin_WrongPassword(t *testing.T) {
	srv := newTestServer(t)
	resp, err := http.Post(srv.URL+"/api/auth/login", "application/json",
		strings.NewReader(`{"email":"admin@hrms.demo","password":"nope"}`))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}
```

Also add a shared decode helper `backend/internal/server/helpers_test.go`:

```go
package server_test

import (
	"encoding/json"
	"net/http"
)

func decodeJSON(resp *http.Response, v any) error {
	return json.NewDecoder(resp.Body).Decode(v)
}
```

- [ ] **Step 6: Run tests to verify they pass**

Run: `go test ./internal/server/... -v`
Expected: PASS (login success + wrong password).

- [ ] **Step 7: Commit**

```bash
git add backend/internal/dto/session.go backend/internal/httpapi/handlers backend/internal/server
git commit -m "feat(backend): login endpoint (bcrypt+JWT) and router skeleton"
```

---

### Task 10: Employees module — DTO, handlers, RBAC

**Files:**
- Create: `backend/internal/dto/employee.go`
- Create: `backend/internal/httpapi/handlers/employees.go`
- Modify: `backend/internal/server/router.go` (mount employee routes)
- Test: `backend/internal/server/employees_test.go`

**Interfaces:**
- Consumes: `db` queries (Task 4), `httpapi` helpers/middleware (Task 8), `handlers.Handlers` (Task 9).
- Produces:
  - `dto.Employee{ ID, Name, Email, Phone, Department, Title string; ManagerID *string; StartDate, Status string; BaseSalary int32; Role string }` with camelCase json; `dto.FromEmployee(db.Employee) dto.Employee`.
  - `dto.EmployeeInput{ Name, Email, Phone, Department, Title string; ManagerID *string; StartDate string; BaseSalary int32; Role string }`.
  - Handler methods: `ListEmployees`, `GetEmployee`, `CreateEmployee`, `UpdateEmployee`, `DeactivateEmployee`.

- [ ] **Step 1: Write the employee DTO + mapper**

`backend/internal/dto/employee.go`:

```go
package dto

import (
	"hrms/backend/internal/db"
)

const dateFmt = "2006-01-02"

type Employee struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Email      string  `json:"email"`
	Phone      string  `json:"phone"`
	Department string  `json:"department"`
	Title      string  `json:"title"`
	ManagerID  *string `json:"managerId"`
	StartDate  string  `json:"startDate"`
	Status     string  `json:"status"`
	BaseSalary int32   `json:"baseSalary"`
	Role       string  `json:"role"`
}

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

func FromEmployee(e db.Employee) Employee {
	var mgr *string
	if e.ManagerID != nil {
		s := e.ManagerID.String()
		mgr = &s
	}
	return Employee{
		ID: e.ID.String(), Name: e.Name, Email: e.Email, Phone: e.Phone,
		Department: e.Department, Title: e.Title, ManagerID: mgr,
		StartDate: e.StartDate.Format(dateFmt), Status: e.Status,
		BaseSalary: e.BaseSalary, Role: e.Role,
	}
}
```

- [ ] **Step 2: Write the employee handlers**

`backend/internal/httpapi/handlers/employees.go`:

```go
package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hrms/backend/internal/db"
	"hrms/backend/internal/dto"
	"hrms/backend/internal/httpapi"
)

func (h *Handlers) ListEmployees(w http.ResponseWriter, r *http.Request) {
	rows, err := h.q.ListEmployees(r.Context())
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "could not list employees")
		return
	}
	out := make([]dto.Employee, 0, len(rows))
	for _, e := range rows {
		out = append(out, dto.FromEmployee(e))
	}
	httpapi.JSON(w, http.StatusOK, out)
}

func (h *Handlers) GetEmployee(w http.ResponseWriter, r *http.Request) {
	caller, _ := httpapi.CallerFrom(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpapi.Error(w, http.StatusNotFound, "not found")
		return
	}
	emp, err := h.q.GetEmployee(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpapi.Error(w, http.StatusNotFound, "not found")
			return
		}
		httpapi.Error(w, http.StatusInternalServerError, "could not load employee")
		return
	}
	if !canViewEmployee(caller, emp) {
		httpapi.Error(w, http.StatusForbidden, "forbidden")
		return
	}
	httpapi.JSON(w, http.StatusOK, dto.FromEmployee(emp))
}

// canViewEmployee: admin any; manager own report or self; employee self only.
func canViewEmployee(c httpapi.Caller, emp db.Employee) bool {
	switch c.Role {
	case "admin":
		return true
	case "manager":
		if emp.ID.String() == c.EmployeeID {
			return true
		}
		return emp.ManagerID != nil && emp.ManagerID.String() == c.EmployeeID
	default:
		return emp.ID.String() == c.EmployeeID
	}
}

func (h *Handlers) CreateEmployee(w http.ResponseWriter, r *http.Request) {
	var in dto.EmployeeInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpapi.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	mgr, err := parseManager(in.ManagerID)
	if err != nil {
		httpapi.Error(w, http.StatusBadRequest, "invalid managerId")
		return
	}
	sd, err := time.Parse(dto.DateFmt, in.StartDate)
	if err != nil {
		httpapi.Error(w, http.StatusBadRequest, "invalid startDate")
		return
	}
	emp, err := h.q.CreateEmployee(r.Context(), db.CreateEmployeeParams{
		Name: in.Name, Email: in.Email, Phone: in.Phone, Department: in.Department,
		Title: in.Title, ManagerID: mgr, StartDate: sd, BaseSalary: in.BaseSalary,
		Role: in.Role, AttendanceRate: 96,
	})
	if err != nil {
		httpapi.Error(w, http.StatusBadRequest, "could not create employee")
		return
	}
	httpapi.JSON(w, http.StatusCreated, dto.FromEmployee(emp))
}

func (h *Handlers) UpdateEmployee(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpapi.Error(w, http.StatusNotFound, "not found")
		return
	}
	existing, err := h.q.GetEmployee(r.Context(), id)
	if err != nil {
		httpapi.Error(w, http.StatusNotFound, "not found")
		return
	}
	// Partial update: start from the current row, overlay provided fields.
	var in dto.EmployeeInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpapi.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	params := db.UpdateEmployeeParams{
		ID: id, Name: existing.Name, Email: existing.Email, Phone: existing.Phone,
		Department: existing.Department, Title: existing.Title, ManagerID: existing.ManagerID,
		StartDate: existing.StartDate, BaseSalary: existing.BaseSalary, Role: existing.Role,
		Status: existing.Status,
	}
	if in.Name != "" {
		params.Name = in.Name
	}
	if in.Email != "" {
		params.Email = in.Email
	}
	if in.Phone != "" {
		params.Phone = in.Phone
	}
	if in.Department != "" {
		params.Department = in.Department
	}
	if in.Title != "" {
		params.Title = in.Title
	}
	if in.BaseSalary != 0 {
		params.BaseSalary = in.BaseSalary
	}
	if in.Role != "" {
		params.Role = in.Role
	}
	if in.StartDate != "" {
		sd, err := time.Parse(dto.DateFmt, in.StartDate)
		if err != nil {
			httpapi.Error(w, http.StatusBadRequest, "invalid startDate")
			return
		}
		params.StartDate = sd
	}
	if in.ManagerID != nil {
		mgr, err := parseManager(in.ManagerID)
		if err != nil {
			httpapi.Error(w, http.StatusBadRequest, "invalid managerId")
			return
		}
		params.ManagerID = mgr
	}
	emp, err := h.q.UpdateEmployee(r.Context(), params)
	if err != nil {
		httpapi.Error(w, http.StatusBadRequest, "could not update employee")
		return
	}
	httpapi.JSON(w, http.StatusOK, dto.FromEmployee(emp))
}

func (h *Handlers) DeactivateEmployee(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpapi.Error(w, http.StatusNotFound, "not found")
		return
	}
	emp, err := h.q.DeactivateEmployee(r.Context(), id)
	if err != nil {
		httpapi.Error(w, http.StatusNotFound, "not found")
		return
	}
	httpapi.JSON(w, http.StatusOK, dto.FromEmployee(emp))
}

func parseManager(s *string) (*uuid.UUID, error) {
	if s == nil || *s == "" {
		return nil, nil
	}
	id, err := uuid.Parse(*s)
	if err != nil {
		return nil, err
	}
	return &id, nil
}
```

- [ ] **Step 3: Export the date format constant**

The handler references `dto.DateFmt`. In `backend/internal/dto/employee.go`, change the unexported `dateFmt` to exported and use it in the mapper:

```go
const DateFmt = "2006-01-02"
```

Update `FromEmployee` to use `e.StartDate.Format(DateFmt)`.

- [ ] **Step 4: Mount employee routes in the router**

Edit `backend/internal/server/router.go` — replace the `r.Route("/api", …)` block with:

```go
	r.Route("/api", func(r chi.Router) {
		r.Post("/auth/login", h.Login)

		r.Group(func(r chi.Router) {
			r.Use(httpapi.RequireAuth(secret))
			r.With(httpapi.RequireRole("admin")).Get("/employees", h.ListEmployees)
			r.With(httpapi.RequireRole("admin")).Post("/employees", h.CreateEmployee)
			r.Get("/employees/{id}", h.GetEmployee) // RBAC inside handler
			r.With(httpapi.RequireRole("admin")).Patch("/employees/{id}", h.UpdateEmployee)
			r.With(httpapi.RequireRole("admin")).Post("/employees/{id}/deactivate", h.DeactivateEmployee)
		})
	})
```

Add the import `"hrms/backend/internal/httpapi"` to `router.go`.

- [ ] **Step 5: Write the failing employees integration test**

`backend/internal/server/employees_test.go`:

```go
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
	// Employee token; find own id via login response is not exposed here, so
	// list as admin to grab two ids: the employee (Chloe/e3) and another.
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
```

- [ ] **Step 6: Run the tests to verify they pass**

Run: `go test ./internal/server/... -v`
Expected: PASS (all login + employees tests).

- [ ] **Step 7: Run the full suite**

Run: `go test ./...`
Expected: PASS across all packages.

- [ ] **Step 8: Commit**

```bash
git add backend/internal/dto/employee.go backend/internal/httpapi/handlers/employees.go backend/internal/server
git commit -m "feat(backend): employees module (list/get/create/update/deactivate) with RBAC"
```

---

### Task 11: Wire the server binary + Dockerfile + Makefile

**Files:**
- Create: `backend/cmd/server/main.go`
- Create: `backend/Dockerfile`
- Create: `backend/Makefile`
- Modify: `backend/README.md`

**Interfaces:**
- Consumes: `config.Load`, `db.Migrate`, `db.NewPool`, `server.NewRouter`.
- Produces: a runnable server binary (`go run ./cmd/server`).

- [ ] **Step 1: Write the server entrypoint**

`backend/cmd/server/main.go`:

```go
package main

import (
	"context"
	"log"
	"net/http"

	"hrms/backend/internal/config"
	"hrms/backend/internal/db"
	"hrms/backend/internal/server"
)

func main() {
	ctx := context.Background()
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if err := db.Migrate(cfg.DatabaseURL); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	r := server.NewRouter(pool, cfg.JWTSecret)
	log.Printf("listening on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, r); err != nil {
		log.Fatal(err)
	}
}
```

- [ ] **Step 2: Verify it builds**

Run: `go build ./...`
Expected: builds with no errors.

- [ ] **Step 3: Write the Dockerfile**

`backend/Dockerfile`:

```dockerfile
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/server ./cmd/server

FROM alpine:3.20
COPY --from=build /out/server /server
EXPOSE 8080
ENTRYPOINT ["/server"]
```

- [ ] **Step 4: Write the Makefile**

`backend/Makefile`:

```makefile
.PHONY: db-up db-down migrate seed run test sqlc

db-up:
	docker compose up -d db

db-down:
	docker compose down

migrate:
	go run ./cmd/migrate

seed:
	go run ./cmd/seed

run:
	go run ./cmd/server

test:
	go test ./...

sqlc:
	sqlc generate
```

- [ ] **Step 5: Update the backend README**

Replace `backend/README.md` with:

```markdown
# HRMS Backend (Go)

REST API implementing the frontend's `ApiClient` contract. See
`docs/superpowers/specs/2026-07-26-hrms-backend-design.md`.

## Local development

1. Copy `.env.example` to `.env` and adjust if needed.
2. `make db-up` — start dev Postgres.
3. `make seed` — apply migrations and load the demo dataset.
4. `make run` — start the API on `:8080`.

Demo accounts: `admin@hrms.demo` / `admin123`, `manager@hrms.demo` / `manager123`,
`employee@hrms.demo` / `employee123`.

## Testing

`make test` — unit + integration tests. Integration tests require Docker
(ephemeral Postgres via testcontainers-go).
```

- [ ] **Step 6: Smoke-test the running server**

Run (with dev Postgres up and `.env` loaded into the environment):

```bash
make db-up
make seed
make run
```

In another shell:

```bash
curl -s -X POST localhost:8080/api/auth/login -H 'content-type: application/json' -d '{"email":"admin@hrms.demo","password":"admin123"}'
```

Expected: JSON containing a `token`, `"role":"admin"`, `"name":"Aisha Rahman"`. Stop the server after verifying.

- [ ] **Step 7: Commit**

```bash
git add backend/cmd/server backend/Dockerfile backend/Makefile backend/README.md
git commit -m "feat(backend): server entrypoint, Dockerfile, Makefile, README"
```

---

### Task 12: CI backend job

**Files:**
- Modify: `.github/workflows/ci.yml`

**Interfaces:**
- Consumes: the whole backend module (build/vet/test).

- [ ] **Step 1: Add the backend job**

Edit `.github/workflows/ci.yml` — add a `backend` job alongside the existing `frontend` job (keep `frontend` unchanged):

```yaml
  backend:
    runs-on: ubuntu-latest
    defaults: { run: { working-directory: backend } }
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with: { go-version: "1.26", cache-dependency-path: backend/go.sum }
      - run: go build ./...
      - run: go vet ./...
      - run: go test ./...
```

- [ ] **Step 2: Verify the workflow is valid YAML locally**

Run: `go vet ./... && go build ./... && go test ./...` from `backend/`
Expected: all pass locally (mirrors what CI runs). The GitHub `ubuntu-latest` runner has Docker for the testcontainers integration tests.

- [ ] **Step 3: Commit**

```bash
git add .github/workflows/ci.yml
git commit -m "ci: add backend build/vet/test job"
```

---

## Self-Review

**Spec coverage (against `2026-07-26-hrms-backend-design.md`):**
- §2 stack/decisions — chi/pgx/sqlc/migrate/jwt/bcrypt/testcontainers all wired (Tasks 1–10); UUIDs (Task 2 schema); `APP_TZ` in config (Task 1). ✅
- §3 architecture / §4 structure — layering as specified, with the import-cycle-avoiding placement (middleware in `httpapi`, router in `server`) noted in Task 8. ✅
- §5 schema — foundation subset (users, employees incl. `attendance_rate`) in Task 2; remaining tables are later phases per §14. ✅ (by design)
- §6 route/RBAC — login + employees routes and the `/employees/{id}` `/me` rule (admin/manager-report/self) in Task 10; role gating via middleware in Task 8. ✅
- §7 auth — bcrypt (Task 6), JWT with role/employeeId/name claims (Task 7), login with password (Task 9), demo passwords (Task 5). The `login(email,password)` contract change is realized server-side; frontend signature update is deferred to the wiring phase (spec §14.9), out of this slice. ✅
- §10 seed — 48 employees + 3 demo users, manager wiring, attendance_rate values (Task 5). Leave/payroll/etc. seed deferred to their module phases. ✅ (by design)
- §11 testing — unit tests (config, auth, middleware) + testcontainers integration tests (migrate, queries, seed, login, employees) (Tasks 1–10); CI backend job (Task 12). ✅
- §12 config — all four env vars (Task 1); `.env.example` documents them + demo passwords. ✅

**Placeholder scan:** No TBD/TODO/"handle edge cases" — every code and test step has concrete content. The one flagged uncertainty (sqlc type-override behavior, Task 4 Step 4) has an explicit remediation path (adjust overrides + regenerate). ✅

**Type consistency check:**
- `db.CreateEmployeeParams` field set (Name, Email, Phone, Department, Title, ManagerID `*uuid.UUID`, StartDate `time.Time`, BaseSalary `int32`, Role, AttendanceRate `int32`) is used identically in Task 4 test, Task 5 seed, and Task 10 handler. ✅
- `GetAuthByEmailRow` fields (`ID uuid.UUID`, `Email`, `PasswordHash`, `Role`, `EmployeeID uuid.UUID`, `EmployeeName`) — the query aliases `e.name AS employee_name` so sqlc emits `EmployeeName`; used in Task 5 test and Task 9 handler. ✅
- `dto.DateFmt` — introduced unexported in Task 10 Step 1 then exported in Step 3 before first cross-package use in the handler (same task); `FromEmployee` updated to match. ✅
- `httpapi.Caller`, `CallerFrom`, `RequireAuth`, `RequireRole` — defined Task 8, consumed Tasks 9–10 with matching signatures. ✅
- `handlers.New(q *db.Queries, secret string)` — defined Task 9, consumed by router Task 9/10. ✅

No gaps requiring new tasks.

---

## Execution Handoff

Plan complete and saved to `docs/superpowers/plans/2026-07-26-hrms-backend-foundation.md`. Two execution options:

1. **Subagent-Driven (recommended)** — I dispatch a fresh subagent per task, review between tasks, fast iteration.
2. **Inline Execution** — Execute tasks in this session using executing-plans, batch execution with checkpoints.

Which approach?
