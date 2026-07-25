# HRMS — UI/UX Design Document

**Product:** Human Resource Management System (demo)
**Platform:** Responsive web app, desktop-first (sidebar layout), mobile-friendly
**Roles:** Admin · Manager · Employee

---

## 1. Design Principles

1. **Role-scoped clarity** — each role sees only its own navigation and actions (RBAC reflected in the UI, not just the backend).
2. **Dashboard-first** — every session starts on a role dashboard that answers "what needs my attention?"
3. **Status-driven UI** — consistent status chips everywhere (Pending / Approved / Rejected / Completed / Active / Inactive / Acknowledged).
4. **Low cognitive load** — max 7 primary nav items per role; forms in single column; progressive disclosure for detail.
5. **Demo-ready polish** — seeded realistic data, empty states designed, toasts and skeleton loaders included.

---

## 2. Visual Design System

### 2.1 Color Palette
| Token | Value | Usage |
|-------|-------|-------|
| Primary | `#4F46E5` (Indigo 600) | Buttons, active nav, links, focus rings |
| Primary hover | `#4338CA` | Hover states |
| Background | `#F8FAFC` (Slate 50) | App canvas |
| Surface | `#FFFFFF` | Cards, tables, modals |
| Border | `#E2E8F0` (Slate 200) | Dividers, card borders, inputs |
| Text primary | `#0F172A` (Slate 900) | Headings, values |
| Text secondary | `#64748B` (Slate 500) | Labels, captions, meta |
| Success | `#16A34A` on `#DCFCE7` | Approved, Present, Completed chips |
| Warning | `#D97706` on `#FEF3C7` | Pending chips, low balance |
| Danger | `#DC2626` on `#FEE2E2` | Rejected, Absent, destructive actions |
| Info | `#2563EB` on `#DBEAFE` | On-leave, informational badges |

### 2.2 Typography
- **Font:** Inter (fallback: system-ui, sans-serif)
- Page title: 24px / semibold
- Section/card title: 16–18px / semibold
- Body: 14px / regular
- Labels & meta: 12–13px / medium, secondary color
- KPI numbers (dashboard): 28–32px / bold

### 2.3 Spacing, Shape, Elevation
- 8px spacing grid; page padding 24–32px
- Card radius 12px; inputs/buttons radius 8px; chips fully rounded
- Elevation: subtle — `0 1px 3px rgba(0,0,0,0.06)` on cards; stronger shadow only on modals/dropdowns

### 2.4 Core Components (shadcn/ui-style)
- **Buttons:** Primary (solid indigo), Secondary (outline), Ghost, Destructive (red). Height 40px.
- **Inputs:** labeled, 40px height, inline validation message below in danger color.
- **Select / Date picker:** calendar popover for date ranges (leave requests).
- **Table:** header row in slate-50, 48–56px rows, hover highlight, right-aligned actions, pagination footer, column sort.
- **Status chip:** pill, 12px text, tinted background per status.
- **Card / KPI card:** icon in tinted square (40px), big number, label, optional trend caption.
- **Modal / Drawer:** modals for confirmations (Run Payroll, Reject with comment); side drawer or dedicated page for long forms (Add Employee, New Review).
- **Toast:** bottom-right, success/error variants.
- **Tabs:** for sub-views (e.g., Leave: My Requests | Balances; Attendance: Today | Monthly).
- **Empty states:** icon + one-line message + primary CTA.
- **Avatar:** initials on tinted circle; used in tables, approvals, topbar.
- **Progress bar:** onboarding completion.

---

## 3. Layout & Navigation

### 3.1 App Shell
- **Left sidebar (240px, white, fixed):** logo "HRMS" top; role-scoped nav with icons; user card at bottom (avatar, name, role badge, logout).
- **Top bar (64px):** page title + breadcrumb, right side: search (admin), notifications bell, avatar menu.
- **Content area:** slate-50 background, max-width ~1200px, 24px gutters.
- **Mobile:** sidebar collapses to hamburger drawer; tables become stacked cards.

### 3.2 Navigation per Role
| Admin | Manager | Employee |
|-------|---------|----------|
| Dashboard | Dashboard | Dashboard |
| Employees | My Team | My Profile |
| Leave Management | Leave Approvals | My Leave |
| Attendance | Team Attendance | My Attendance |
| Payroll | Team Reviews | My Payslips |
| Onboarding | — | My Onboarding |
| Performance | — | My Reviews |
| Settings (Leave Policies) | — | — |

---

## 4. Screen Specifications

### 4.1 Login
- Centered card (400px) on soft gradient/slate background; app logo + "Sign in to HRMS".
- Email, password, primary "Sign in" button full-width; error banner for invalid credentials.
- Demo helper: small "Demo accounts" hint listing admin/manager/employee test logins.

### 4.2 Admin Dashboard
- **Row 1 — 4 KPI cards:** Total Employees, Pending Leave Requests, Present Today (%), Last Payroll Cost.
- **Row 2:** Headcount by Department (bar/donut chart card) · Pending Leave list (top 5, approve/reject inline).
- **Row 3:** Onboarding progress list (new hires + progress bars) · Recent activity feed.

### 4.3 Employees (Admin)
- Toolbar: search by name/email, filters (Department, Status), "+ Add Employee" primary button.
- Table columns: Avatar+Name, Email, Department, Job Title, Manager, Hire Date, Status chip, Actions (View/Edit/Deactivate).
- **Add/Edit Employee:** drawer or page; sections — Personal (name, email, phone), Job (department, title, manager select, hire date, role), Compensation (base salary, allowances). Save/Cancel sticky footer.
- **Employee detail:** header card (avatar, name, title, dept, status) + tabs: Overview · Leave · Attendance · Payslips · Reviews · Onboarding.

### 4.4 Leave — Employee ("My Leave")
- Top: 3 balance cards (Annual, Sick, Unpaid — used vs remaining, small progress ring/bar).
- "Request Leave" primary button → modal/drawer: type select, date-range picker, auto-computed days, reason textarea, live remaining-balance note.
- Table: Type, Dates, Days, Reason, Status chip, Applied On; cancel action while Pending.

### 4.5 Leave Approvals — Manager
- Tabs: Pending | History. Pending list as cards or table: employee avatar+name, type, date range, days, reason (truncated), remaining balance.
- Row actions: **Approve** (success button), **Reject** (opens modal requiring comment).
- Conflict hint line: "⚠ 2 team members already on leave in this range."

### 4.6 Leave Management — Admin
- Company-wide table with filters (status, department, type); override approve/reject; "Adjust Balance" action per employee (modal: type, +/- days, note).
- **Settings → Leave Policies:** editable list of leave types with annual entitlement days.

### 4.7 Attendance — Employee
- Hero card: today's date, big **Check In / Check Out** button, checked-in time, live hours.
- Monthly view: calendar grid or table — each day colored by status (Present / Absent / Leave / Weekend), hours worked.
- Summary chips: Present days, Leave days, Absent days this month.

### 4.8 Team Attendance — Manager / Attendance — Admin
- Date selector (default today); table: employee, check-in, check-out, hours, status chip.
- Toggle to monthly matrix (employees × days) with colored cells; department filter for Admin.

### 4.9 Payroll — Admin
- Header: month selector + **Run Payroll** primary button (disabled if already run).
- Pre-run table: employee, base, allowances, deductions, net pay; footer totals.
- Run Payroll → confirmation modal (period, headcount, total cost) → success toast; run appears in **Payroll History** (period, date run, headcount, total, status Completed).
- Drill into a run → list of payslips.

### 4.10 My Payslips — Employee
- Table/cards: Period, Gross, Deductions, Net Pay, action "View".
- **Payslip detail:** printable layout — company header, employee info block, Earnings table, Deductions table, bold Net Pay row, Download/Print button.

### 4.11 Onboarding
- **Employee:** checklist card list — checkbox, task title, description, due hint; progress bar "3 of 6 completed"; completed tasks styled struck/greyed.
- **Admin:** new-hire table with progress bars; detail view shows per-task status; add/remove task.

### 4.12 Performance Reviews
- **Manager — Team Reviews:** direct-report list with last review date and "New Review" button. Review form: period select, 1–5 star/segmented ratings for competencies (e.g., Quality, Communication, Ownership), Strengths textarea, Areas to Improve textarea, Overall comments → Submit.
- **Employee — My Reviews:** list by period with status (Submitted / Acknowledged); detail shows ratings (read-only stars), comments, **Acknowledge** button.

### 4.13 My Profile — Employee
- Two-column cards: Personal Info (editable: phone, address, emergency contact) · Job Info (read-only: department, title, manager, hire date). Save button on editable card only.

---

## 5. Interaction & Feedback Patterns
- **Toasts** on every create/approve/reject/run action; destructive actions always behind a confirmation modal.
- **Skeleton loaders** for tables and KPI cards.
- **Inline validation** on blur; submit disabled until form valid.
- **Optimistic status updates** for approve/reject with rollback on error.
- **Empty states** per module ("No leave requests yet — Request Leave").

## 6. Accessibility & Responsiveness
- WCAG AA contrast; visible focus rings (indigo); full keyboard operability for forms and tables.
- Breakpoints: ≥1280 full layout · 768–1279 condensed sidebar (icons) · <768 drawer nav + card-stacked tables.
