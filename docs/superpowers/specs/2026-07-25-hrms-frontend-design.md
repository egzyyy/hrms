# HRMS Frontend — Design Spec

**Date:** 2026-07-25
**Product:** Human Resources Management System (HRMS) for small business (<100 employees) — demo build
**Scope of this spec:** The **React frontend**, built frontend-first against a mock API layer, plus repo structure and CI. The Go backend and CD are scaffolded/stubbed only.

---

## 1. Context & source documents

This spec builds on three existing documents in the repo — it does not replace them:

- `HRMS_Requirement.pdf` — the full SDLC plan (requirements, data model, phases, testing, deployment).
- `design (1).md` — the detailed UI/UX design (visual system, screen specs, interaction patterns).
- `user_journey.md` — role-based user journeys and the end-to-end demo script.
- `stitch_modern_hrms_design_system/` — the Stitch design system: `DESIGN.md` (tokens/components) + 20 screen HTML mockups with screenshots.

The visual design is considered **done**. This spec covers how we turn it into a working React application.

## 2. Decisions locked during brainstorming

1. **Build strategy:** Frontend-first against a mock/stub API layer. Every screen is clickable immediately; the real Go endpoints swap in later behind the same typed interface.
2. **Feature scope:** All 6 modules, matching the 20 Stitch screens, built straightforwardly (no over-engineering, minimal edge cases). PDF-only extras are **out of scope for this build**: offboarding checklist, review-cycle configuration, company-wide leave calendar, birthdays/anniversaries widget, profile documents.
3. **Frontend stack:** Vite + React + TypeScript + Tailwind CSS + shadcn/ui.
4. **Auth:** Mock auth with seeded accounts (admin / manager / employee) plus a dev role-switcher, all behind a swappable auth interface so a real Go/JWT login drops in later without touching screens.
5. **CI/CD:** Monorepo with GitHub Actions CI now (lint, type-check, test, build). Dockerfile + deploy workflow are documented stubs to fill in once a host is chosen.

## 3. Repository & project structure

A monorepo rooted at the existing project folder:

```
HRMS/
├── frontend/                 # Vite + React + TS (this build)
│   ├── src/
│   │   ├── app/              # router, providers, app shell
│   │   ├── components/ui/    # shadcn primitives (generated)
│   │   ├── components/       # shared HRMS components (StatusChip, KpiCard, DataTable, PageHeader, EmptyState, SkeletonLoader)
│   │   ├── features/         # one folder per module: dashboard, employees, leave, attendance, payroll, onboarding, reviews
│   │   ├── lib/api/          # API client interface + mock implementation + seed data
│   │   ├── lib/auth/         # auth context, RoleGuard, role-switcher
│   │   └── styles/           # tailwind config mapping Stitch tokens
│   └── (vite config, package.json, tsconfig, etc.)
├── backend/                  # Go API — placeholder dir + README now, built in a later phase
├── docs/                     # existing design docs + this spec
└── .github/workflows/ci.yml  # lint + type-check + test + build
```

**Rationale:** one clone, one CI run, a clean frontend/backend boundary. The `backend/` folder is a placeholder now so the structure is ready when the Go API is built.

## 4. Frontend architecture

### 4.1 Routing & app shell
- **React Router.** A protected `AppLayout` (240px sidebar + 64px topbar, per the design system) wraps all authenticated routes. `/login` sits outside the layout.
- On login, the resolved role routes to that role's dashboard (Admin → Admin Dashboard, Manager → Manager Dashboard, Employee → My Dashboard).

### 4.2 RBAC in the UI
- A single `role` value drives both navigation and access.
- Navigation is a per-role config array matching the design doc's nav table (max ~7 items per role).
- `<RoleGuard allow={[...roles]}>` wraps routes; a disallowed role is redirected to its own dashboard (or an "Access denied" state), mirroring backend RBAC in the UI.

### 4.3 The mock API seam (key architectural boundary)
- Every screen talks to a typed `api.*` interface, e.g. `api.employees.list()`, `api.leave.request()`, `api.leave.approve()`, `api.payroll.run()`, `api.attendance.checkIn()`.
- Two implementations satisfy this interface:
  - `mockApi` — in-memory, reads/writes seed data, simulates network latency and occasional errors.
  - `httpApi` (later) — calls the Go backend.
- Selection is by environment flag. **Screens and hooks never change when the backend arrives.**

### 4.4 State management
- **Server state:** TanStack Query for fetching, caching, and optimistic updates (design doc requires optimistic approve/reject with rollback).
- **Auth/UI state:** a small React auth context plus local component state. No heavyweight global store needed at this scale.

### 4.5 Data model (TypeScript types, shared by mock + screens)
Exactly the PDF's entities:
- **Employee:** id, name, contact, department, title, manager_id, start_date, status
- **LeaveRequest:** id, employee_id, type, start_date, end_date, status, approver_id
- **LeaveBalance:** employee_id, type, balance_days
- **PayrollRun** / payslip: id, period, employee_id, base_pay, deductions, net_pay, status
- **OnboardingTask:** id, employee_id, task_name, status, due_date
- **Review:** id, employee_id, reviewer_id, cycle, rating, feedback, status

Status enums are centralized (Pending / Approved / Rejected / Completed / Active / Inactive / Acknowledged / Present / Absent / On-leave) and drive the `StatusChip` component.

## 5. Design-system → code mapping

- Tailwind config is generated **from the Stitch `DESIGN.md` tokens**: the indigo/slate palette, Inter type scale (`headline-lg`, `kpi-value`, `body-base`, `label-*`), radii (card 12px / control 8px / chip full), 8px spacing scale, and 240px/64px shell dimensions. No values are eyeballed.
- shadcn/ui primitives (Button, Input, Select, Date picker, Dialog, Drawer, Table, Tabs, Toast, Avatar, Badge, Progress) are themed to those tokens.
- Those primitives are wrapped into the HRMS-specific components the design doc names: **StatusChip, KpiCard, DataTable (sortable + paginated), PageHeader/Breadcrumb, EmptyState, SkeletonLoader.**
- The 20 Stitch HTML screens are the **visual reference** for each screen's layout; screens are ported into React using the shared components rather than copying raw HTML.

## 6. Screen inventory (build surface)

**Shared:** Login · AppShell (sidebar + topbar + dev role-switcher)

**Admin:** Dashboard · Employees list · Add/Edit Employee (drawer) · Employee detail (tabbed) · Leave Management · Attendance · Payroll + Payslip detail · Onboarding tracker · Leave Policies (settings)

**Manager:** Dashboard · Leave Approvals (Pending/History) · Team Attendance · Team Reviews · Review form

**Employee:** Dashboard · My Profile · My Leave + Request modal · My Attendance (check in/out) · My Payslips + Payslip detail · My Onboarding checklist · My Reviews + Acknowledge

This is the complete Stitch 20-screen set.

## 7. Interaction & feedback patterns (from design doc)
- Toasts on every create/approve/reject/run action.
- Destructive actions behind a confirmation modal.
- Skeleton loaders for tables and KPI cards.
- Inline validation on blur; submit disabled until valid.
- Optimistic status updates with rollback on error.
- Designed empty states per module.
- WCAG AA contrast, visible indigo focus rings, keyboard-operable forms and tables.

## 8. Seed data
Realistic seeded dataset so every screen has believable content on first load and the end-to-end demo script (from `user_journey.md` §6) works: a set of employees across departments with managers, leave balances and requests in mixed states, one or more payroll runs with payslips, onboarding tasks at varying completion, and reviews in Submitted/Acknowledged states. Three demo login accounts (admin, manager, employee).

## 9. CI & testing

### 9.1 CI (GitHub Actions)
On every push and pull request: install → ESLint → `tsc` type-check → Vitest unit tests → `vite build`. Any red fails the PR.

### 9.2 Testing strategy
Vitest + React Testing Library focused on high-value logic, not pixels:
- RBAC route guards (each role sees only permitted routes).
- Leave-days computation and balance deduction on approval.
- Payroll totals reconciliation across a run.
- Form validation (dates, insufficient balance, required fields).
- Core flow smoke tests: submit leave, approve leave, check in/out, run payroll, acknowledge review.

### 9.3 CD (stub)
`frontend/Dockerfile` and a commented `.github/workflows/deploy.yml` with TODOs, ready to target a host (frontend static host + Go service) when chosen.

## 10. Out of scope for this build
- Go backend implementation (placeholder dir only).
- Real authentication / JWT.
- Actual deployment / live CD.
- PDF-only extras listed in §2.2 (offboarding, review-cycle config, company leave calendar, birthdays/anniversaries, profile documents).
- Bank/payroll disbursement integration (explicitly v2 per the requirement doc).

## 11. Phasing (feeds the implementation plan)
1. Scaffold: Vite + TS + Tailwind (Stitch tokens) + shadcn + router + CI green on an empty app.
2. App shell + auth (mock login, role-switcher, RoleGuard) + shared components + seed data + mock API seam.
3. Dashboards (all 3 roles).
4. Employees module (list, add/edit, detail).
5. Attendance & Leave module (request, approvals, admin, check in/out).
6. Payroll module (run table, payslip detail, history).
7. Onboarding module (checklists, admin tracker).
8. Performance Reviews module (form, my reviews, acknowledge).

Each phase ends with CI green and the module's core flow working against mock data.
