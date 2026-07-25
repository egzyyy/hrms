# HRMS — User Journey Document

**Product:** Human Resource Management System (HRMS) — demo build
**Personas:** Admin (HR), Manager, Employee (self-service)
**Scope:** Authentication & RBAC, Employee Management, Leave Management, Attendance, Payroll, Onboarding, Performance Reviews, Role-based Dashboards

---

## 1. Personas & Goals

### 1.1 Admin (HR)
- Manage all employee records (create, edit, deactivate)
- Approve/adjust leave and configure leave policies & balances
- Run payroll and publish payslips
- Manage onboarding checklists for new hires
- View company-wide dashboards (headcount, pending leave, attendance, payroll cost)

### 1.2 Manager
- Lead direct reports: approve/reject their leave requests
- View team attendance and leave calendar
- Submit and view performance reviews for direct reports
- View team-level dashboard widgets (pending approvals, who's out today)

### 1.3 Employee
- View/edit own profile (limited fields)
- Submit leave requests; track leave balance and request status
- Check in / check out daily; view own attendance history
- View/download own payslips
- Complete assigned onboarding tasks
- View and acknowledge own performance reviews

---

## 2. Entry Journey — Authentication (All Roles)

| Step | Screen | Action | Outcome |
|------|--------|--------|---------|
| 1 | Login | Enter email + password | Credentials validated |
| 2 | Login | Submit | Session created; role resolved (RBAC) |
| 3 | Redirect | — | Routed to role-specific dashboard: Admin → Admin Dashboard, Manager → Manager Dashboard, Employee → My Dashboard |
| Alt | Login | Wrong credentials | Inline error, stay on login |
| Alt | Any protected route | Not authenticated / wrong role | Redirected to login or "Access denied" |

**Emotional goal:** zero friction; user lands on relevant information within 2 clicks.

---

## 3. Employee Journeys

### 3.1 Submit a Leave Request (core demo flow)
1. Employee logs in → **My Dashboard** shows leave balance card (e.g., Annual 12/16 remaining).
2. Clicks **"Request Leave"** (dashboard quick action or Leave page).
3. **New Leave Request** form: leave type (Annual / Sick / Unpaid), start date, end date, reason. Days auto-calculated; remaining balance shown live.
4. Submits → toast confirmation → request appears in **My Leave Requests** list with status **Pending** and the approver (their manager) shown.
5. Receives status change (Approved/Rejected) — status chip updates; balance deducts on approval.

**Edge cases:** insufficient balance (block + inline warning), overlapping dates (warning), end date before start date (validation).

### 3.2 Daily Attendance
1. Employee opens **My Dashboard** → attendance widget shows today's status ("Not checked in").
2. Clicks **Check In** → timestamp recorded, button flips to **Check Out**.
3. At end of day clicks **Check Out** → total hours computed.
4. **My Attendance** page: monthly calendar/table view — present, absent, on-leave, hours per day.

### 3.3 View Payslip
1. Employee → **My Payslips** → list by month (period, net pay, status).
2. Opens a payslip → detail view: earnings (basic, allowances), deductions, net pay.
3. Downloads/prints payslip.

### 3.4 Onboarding (new hire)
1. New employee logs in first time → dashboard shows **Onboarding checklist** card with progress (e.g., 2/6 complete).
2. Opens checklist → tasks (submit documents, complete profile, security training, meet the team…).
3. Marks tasks complete → progress bar updates; Admin sees completion status.

### 3.5 Performance Review (receive & acknowledge)
1. Employee gets a review from manager → appears in **My Reviews**.
2. Opens review → sees period, ratings, strengths, areas to improve, comments.
3. Clicks **Acknowledge** → status becomes Acknowledged; visible to manager/admin.

### 3.6 Profile
1. **My Profile** → views personal info, job info (read-only: department, title, manager, salary), editable limited fields (phone, address, emergency contact).
2. Saves → confirmation toast.

---

## 4. Manager Journeys

### 4.1 Approve / Reject Leave (core demo flow)
1. Manager logs in → **Manager Dashboard** shows **Pending Approvals** widget (count + list).
2. Clicks a pending request → detail: employee, type, dates, days, reason, employee's remaining balance, team calendar conflict hint ("2 others on leave that week").
3. Clicks **Approve** (or **Reject** with a required comment).
4. Request status updates; employee's balance auto-deducts on approval; item leaves the pending queue.

### 4.2 Team Attendance
1. **Team Attendance** page → today view: each direct report with status (Checked in 9:02 / On leave / Absent).
2. Switch to monthly view per employee; filter by date range.

### 4.3 Submit Performance Review
1. **Team Reviews** → list of direct reports with last review date / due status.
2. Clicks **New Review** for an employee → form: review period, ratings (e.g., 1–5 across competencies), strengths, improvements, overall comments.
3. Submits → status **Submitted**; employee is notified to acknowledge.

### 4.4 Manager Dashboard (daily loop)
- Widgets: Pending leave approvals, Who's out today, Team headcount, Reviews due.

---

## 5. Admin Journeys

### 5.1 Manage Employees (CRUD)
1. **Employees** page → searchable, filterable table (department, status, role).
2. **Add Employee** → form: name, email, department, job title, manager, hire date, salary, role, status → save → appears in table; login is provisioned; onboarding checklist auto-assigned.
3. Edit employee → update fields (e.g., promote, change manager, adjust salary).
4. Deactivate employee → status becomes Inactive (no hard delete in demo).

### 5.2 Leave Administration
1. **Leave Management (Admin)** → all requests across company; filter by status/department.
2. Can approve/reject any request (override), and **adjust balances** per employee.
3. **Leave Policies** → configure leave types and annual entitlements.

### 5.3 Run Payroll (core demo flow)
1. **Payroll** page → select month → sees employee list with base salary, allowances, deductions, computed net.
2. Clicks **Run Payroll** → confirmation modal (period, total cost, headcount).
3. Confirms → payroll run created, payslips generated for all active employees, status **Completed**; employees can now see payslips.
4. Views past payroll runs and drills into any payslip.

### 5.4 Onboarding Administration
1. **Onboarding** page → new hires with checklist progress bars.
2. Opens a hire → sees task-level status; can add/remove tasks or mark on behalf.

### 5.5 Admin Dashboard (daily loop)
- Widgets: Total headcount (+ by department), Pending leave requests (company-wide), Attendance today (% present), Upcoming payroll / last payroll cost, New hires onboarding progress.

---

## 6. Cross-Journey Demo Script (end-to-end)

1. **Login as Employee** → submit Annual Leave request (3 days).
2. **Login as Manager** → see it in Pending Approvals → approve.
3. **Back as Employee** → status Approved, balance reduced.
4. **Employee** checks in for attendance.
5. **Login as Admin** → run payroll for the month → payslips generated.
6. **Employee** views new payslip.
7. **Manager** submits a performance review → **Employee** acknowledges it.
8. **Admin** dashboard reflects everything: headcount, leave, attendance, payroll cost.

---

## 7. Journey-Level UX Principles

- **Role-first navigation:** sidebar items differ by role; users never see actions they can't perform.
- **Status transparency:** every request/record has a clear status chip (Pending / Approved / Rejected / Completed / Draft).
- **Two-click rule:** the top task per role (request leave / approve leave / run payroll) is reachable from the dashboard in ≤2 clicks.
- **Feedback everywhere:** toasts on submit, inline validation, optimistic status updates.
- **Demo-ready:** seeded data so every screen has believable content on first load.
