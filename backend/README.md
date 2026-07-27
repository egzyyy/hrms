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
