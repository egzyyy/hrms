# HRMS Frontend Foundation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Stand up the HRMS React frontend foundation — scaffold, design tokens, mock API seam, mock auth, app shell, and shared components — so the six feature modules can be built on top against clickable mock data.

**Architecture:** Vite + React + TypeScript single-page app. Every screen talks to a typed `api` interface with a swappable mock implementation reading from in-memory seed data. A React auth context holds the current role and drives both navigation and `RoleGuard`-protected routes. Tailwind is configured from the Stitch design tokens and shadcn/ui primitives are wrapped into HRMS-specific components.

**Tech Stack:** Vite, React 19, TypeScript, Tailwind CSS (v3), shadcn/ui, React Router, TanStack Query, Vitest, React Testing Library, GitHub Actions. (The scaffold pulled the current-latest majors — React 19, TS 6, Vite 8, Vitest 4; module plans should target React 19 idioms.)

## Global Constraints

- Frontend lives in `frontend/` at the repo root (monorepo; `backend/` is a placeholder).
- Package manager: `npm`. All commands run from `frontend/`.
- TypeScript strict mode on; CI fails on any `tsc`, ESLint, Vitest, or `vite build` error.
- Design tokens are copied verbatim from `stitch_modern_hrms_design_system/modern_hrms/DESIGN.md` — no eyeballed values.
- Primary `#4F46E5`, background `#F8FAFC`, surface `#FFFFFF`, border `#E2E8F0`, text-primary `#0F172A`, text-secondary `#64748B`. Status pairs: success `#16A34A`/`#DCFCE7`, warning `#D97706`/`#FEF3C7`, danger `#DC2626`/`#FEE2E2`, info `#2563EB`/`#DBEAFE`. Font: Inter.
- Sidebar 240px, topbar 64px, card radius 12px, control radius 8px, 8px spacing grid.
- Roles are exactly `"admin" | "manager" | "employee"`.
- Every screen calls the `api` interface — never mock data or `fetch` directly.

## File Structure

```
frontend/
├── index.html
├── package.json
├── tsconfig.json
├── vite.config.ts                 # Vite + Vitest config, @ alias
├── tailwind.config.ts             # Stitch tokens
├── postcss.config.js
├── .eslintrc.cjs
├── src/
│   ├── main.tsx                   # entry: providers + router
│   ├── styles/index.css           # tailwind directives + Inter + focus ring
│   ├── lib/
│   │   ├── types.ts               # domain types + status enums
│   │   ├── seed.ts                # seed dataset + demo accounts
│   │   ├── api/
│   │   │   ├── index.ts           # `api` singleton (selects impl)
│   │   │   ├── types.ts           # ApiClient interface
│   │   │   └── mockApi.ts         # in-memory implementation
│   │   ├── auth/
│   │   │   ├── AuthContext.tsx    # provider + useAuth
│   │   │   └── RoleGuard.tsx      # route guard
│   │   └── nav.ts                 # per-role nav config
│   ├── components/
│   │   ├── ui/                    # shadcn primitives (generated)
│   │   ├── StatusChip.tsx
│   │   ├── KpiCard.tsx
│   │   ├── DataTable.tsx
│   │   ├── PageHeader.tsx
│   │   ├── EmptyState.tsx
│   │   └── SkeletonLoader.tsx
│   └── app/
│       ├── AppLayout.tsx          # sidebar + topbar shell
│       ├── Sidebar.tsx
│       ├── Topbar.tsx             # incl. dev role-switcher
│       ├── LoginPage.tsx
│       └── router.tsx             # route table
└── .github/workflows/ci.yml       # (at repo root)
```

---

### Task 1: Scaffold Vite + React + TS and Tailwind tokens

**Files:**
- Create: `frontend/` (Vite scaffold), `frontend/tailwind.config.ts`, `frontend/src/styles/index.css`
- Modify: `frontend/src/App.tsx`, `frontend/vite.config.ts`

**Interfaces:**
- Consumes: nothing.
- Produces: a running Vite app; Tailwind classes `bg-background`, `text-primary`, `bg-primary`, `font-sans` (Inter) resolve to the Stitch tokens.

- [ ] **Step 1: Scaffold the project**

Run from repo root:
```bash
npm create vite@latest frontend -- --template react-ts
cd frontend
npm install
npm install -D tailwindcss postcss autoprefixer @types/node
npx tailwindcss init -p
```

- [ ] **Step 2: Add the `@` path alias**

Edit `frontend/vite.config.ts`:
```ts
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import path from "node:path";

export default defineConfig({
  plugins: [react()],
  resolve: { alias: { "@": path.resolve(__dirname, "./src") } },
});
```
Add to `frontend/tsconfig.json` `compilerOptions`: `"baseUrl": ".", "paths": { "@/*": ["./src/*"] }`.

- [ ] **Step 3: Configure Tailwind with Stitch tokens**

Replace `frontend/tailwind.config.ts` (rename from `.js`):
```ts
import type { Config } from "tailwindcss";

export default {
  content: ["./index.html", "./src/**/*.{ts,tsx}"],
  theme: {
    extend: {
      colors: {
        primary: { DEFAULT: "#4F46E5", hover: "#4338CA" },
        background: "#F8FAFC",
        surface: "#FFFFFF",
        border: "#E2E8F0",
        "text-primary": "#0F172A",
        "text-secondary": "#64748B",
        success: { DEFAULT: "#16A34A", bg: "#DCFCE7" },
        warning: { DEFAULT: "#D97706", bg: "#FEF3C7" },
        danger: { DEFAULT: "#DC2626", bg: "#FEE2E2" },
        info: { DEFAULT: "#2563EB", bg: "#DBEAFE" },
      },
      fontFamily: { sans: ["Inter", "system-ui", "sans-serif"] },
      borderRadius: { card: "12px", control: "8px" },
      spacing: { sidebar: "240px", topbar: "64px" },
    },
  },
  plugins: [],
} satisfies Config;
```

- [ ] **Step 4: Set up global styles**

Replace `frontend/src/styles/index.css`:
```css
@import url("https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&display=swap");
@tailwind base;
@tailwind components;
@tailwind utilities;

body { @apply bg-background text-text-primary font-sans; }
:focus-visible { @apply outline-none ring-2 ring-primary ring-offset-2; }
```
Import it in `frontend/src/main.tsx`: `import "@/styles/index.css";` (remove the default `index.css` import).

- [ ] **Step 5: Verify the app builds and runs**

Replace `frontend/src/App.tsx`:
```tsx
export default function App() {
  return <div className="p-8 bg-primary text-white rounded-card">HRMS</div>;
}
```
Run: `npm run build`
Expected: build succeeds, no TypeScript errors.

- [ ] **Step 6: Commit**

```bash
git add frontend/
git commit -m "feat: scaffold Vite React TS app with Stitch Tailwind tokens"
```

---

### Task 2: Wire up Vitest + React Testing Library

**Files:**
- Modify: `frontend/vite.config.ts`, `frontend/package.json`
- Create: `frontend/src/test/setup.ts`, `frontend/src/App.test.tsx`

**Interfaces:**
- Consumes: Task 1 app.
- Produces: `npm test` runs Vitest in jsdom; `render`/`screen` from RTL work in all later tests.

- [ ] **Step 1: Install test deps**

```bash
npm install -D vitest jsdom @testing-library/react @testing-library/jest-dom @testing-library/user-event
```

- [ ] **Step 2: Write the failing test**

Create `frontend/src/App.test.tsx`:
```tsx
import { render, screen } from "@testing-library/react";
import { describe, it, expect } from "vitest";
import App from "./App";

describe("App", () => {
  it("renders the HRMS wordmark", () => {
    render(<App />);
    expect(screen.getByText("HRMS")).toBeInTheDocument();
  });
});
```

- [ ] **Step 3: Run it — expect failure (no test config yet)**

Run: `npx vitest run`
Expected: FAIL — Vitest not configured / `toBeInTheDocument` not a function.

- [ ] **Step 4: Configure Vitest**

Add to `frontend/vite.config.ts` the `test` block:
```ts
  test: {
    globals: true,
    environment: "jsdom",
    setupFiles: ["./src/test/setup.ts"],
  },
```
Create `frontend/src/test/setup.ts`:
```ts
import "@testing-library/jest-dom";
```
Add scripts to `frontend/package.json`: `"test": "vitest run"`, `"test:watch": "vitest"`.

- [ ] **Step 5: Run tests — expect pass**

Run: `npm test`
Expected: PASS (1 test).

- [ ] **Step 6: Commit**

```bash
git add frontend/
git commit -m "test: configure Vitest + React Testing Library"
```

---

### Task 3: GitHub Actions CI

**Files:**
- Create: `.github/workflows/ci.yml` (repo root)
- Modify: `frontend/package.json` (ensure `lint`, `build`, `test` scripts)

**Interfaces:**
- Consumes: Tasks 1–2 scripts.
- Produces: CI that runs lint → type-check → test → build on push/PR.

- [ ] **Step 1: Ensure package scripts exist**

In `frontend/package.json` `scripts`, confirm/add:
```json
"lint": "eslint . --max-warnings 0",
"typecheck": "tsc --noEmit",
"test": "vitest run",
"build": "tsc --noEmit && vite build"
```

- [ ] **Step 2: Write the CI workflow**

Create `.github/workflows/ci.yml`:
```yaml
name: CI
on:
  push: { branches: [main] }
  pull_request:
jobs:
  frontend:
    runs-on: ubuntu-latest
    defaults: { run: { working-directory: frontend } }
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with: { node-version: "20", cache: "npm", cache-dependency-path: frontend/package-lock.json }
      - run: npm ci
      - run: npm run lint
      - run: npm run typecheck
      - run: npm test
      - run: npm run build
```

- [ ] **Step 3: Verify the pipeline locally**

Run: `cd frontend && npm run lint && npm run typecheck && npm test && npm run build`
Expected: all four succeed.

- [ ] **Step 4: Commit**

```bash
git add .github/ frontend/package.json
git commit -m "ci: add GitHub Actions frontend pipeline"
```

---

### Task 4: Domain types and status enums

**Files:**
- Create: `frontend/src/lib/types.ts`, `frontend/src/lib/types.test.ts`

**Interfaces:**
- Consumes: nothing.
- Produces: types `Role`, `Employee`, `LeaveRequest`, `LeaveBalance`, `Payslip`, `PayrollRun`, `OnboardingTask`, `Review`, and `Status` union; helper `statusVariant(status): "success"|"warning"|"danger"|"info"|"neutral"`.

- [ ] **Step 1: Write the failing test**

Create `frontend/src/lib/types.test.ts`:
```ts
import { describe, it, expect } from "vitest";
import { statusVariant } from "./types";

describe("statusVariant", () => {
  it("maps Approved to success and Pending to warning", () => {
    expect(statusVariant("Approved")).toBe("success");
    expect(statusVariant("Pending")).toBe("warning");
    expect(statusVariant("Rejected")).toBe("danger");
    expect(statusVariant("On-leave")).toBe("info");
    expect(statusVariant("Inactive")).toBe("neutral");
  });
});
```

- [ ] **Step 2: Run it — expect failure**

Run: `npx vitest run src/lib/types.test.ts`
Expected: FAIL — cannot find module `./types`.

- [ ] **Step 3: Implement the types**

Create `frontend/src/lib/types.ts`:
```ts
export type Role = "admin" | "manager" | "employee";

export type Status =
  | "Pending" | "Approved" | "Rejected" | "Completed"
  | "Active" | "Inactive" | "Acknowledged" | "Submitted"
  | "Present" | "Absent" | "On-leave";

export type StatusVariant = "success" | "warning" | "danger" | "info" | "neutral";

export function statusVariant(status: Status): StatusVariant {
  switch (status) {
    case "Approved": case "Completed": case "Active": case "Present":
    case "Acknowledged": return "success";
    case "Pending": case "Submitted": return "warning";
    case "Rejected": case "Absent": return "danger";
    case "On-leave": return "info";
    default: return "neutral";
  }
}

export type LeaveType = "Annual" | "Sick" | "Unpaid";

export interface Employee {
  id: string; name: string; email: string; phone: string;
  department: string; title: string; managerId: string | null;
  startDate: string; status: Extract<Status, "Active" | "Inactive">;
  baseSalary: number; role: Role;
}
export interface LeaveRequest {
  id: string; employeeId: string; type: LeaveType;
  startDate: string; endDate: string; days: number; reason: string;
  status: Extract<Status, "Pending" | "Approved" | "Rejected">;
  approverId: string | null; appliedOn: string;
}
export interface LeaveBalance { employeeId: string; type: LeaveType; entitlement: number; used: number; }
export interface Payslip { id: string; runId: string; employeeId: string; basePay: number; allowances: number; deductions: number; netPay: number; }
export interface PayrollRun { id: string; period: string; runDate: string; headcount: number; totalCost: number; status: Extract<Status, "Completed">; }
export interface OnboardingTask { id: string; employeeId: string; taskName: string; description: string; dueDate: string; done: boolean; }
export interface Review {
  id: string; employeeId: string; reviewerId: string; cycle: string;
  ratings: Record<string, number>; strengths: string; improvements: string; comments: string;
  status: Extract<Status, "Submitted" | "Acknowledged">;
}
```

- [ ] **Step 4: Run it — expect pass**

Run: `npx vitest run src/lib/types.test.ts`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/lib/types.ts frontend/src/lib/types.test.ts
git commit -m "feat: add HRMS domain types and status variants"
```

---

### Task 5: Seed dataset and demo accounts

**Files:**
- Create: `frontend/src/lib/seed.ts`, `frontend/src/lib/seed.test.ts`

**Interfaces:**
- Consumes: Task 4 types.
- Produces: `createSeed(): SeedData` returning `{ employees, leaveRequests, leaveBalances, payrollRuns, payslips, onboardingTasks, reviews }`; `DEMO_ACCOUNTS: { email, role, employeeId }[]` with one admin, one manager, one employee.

- [ ] **Step 1: Write the failing test**

Create `frontend/src/lib/seed.test.ts`:
```ts
import { describe, it, expect } from "vitest";
import { createSeed, DEMO_ACCOUNTS } from "./seed";

describe("seed data", () => {
  it("provides one account per role and a non-empty employee roster", () => {
    const roles = DEMO_ACCOUNTS.map((a) => a.role).sort();
    expect(roles).toEqual(["admin", "employee", "manager"]);
    const seed = createSeed();
    expect(seed.employees.length).toBeGreaterThanOrEqual(6);
    // every demo account maps to a real employee
    for (const acct of DEMO_ACCOUNTS) {
      expect(seed.employees.find((e) => e.id === acct.employeeId)).toBeDefined();
    }
  });

  it("has at least one pending leave request for the approvals demo", () => {
    expect(createSeed().leaveRequests.some((r) => r.status === "Pending")).toBe(true);
  });
});
```

- [ ] **Step 2: Run it — expect failure**

Run: `npx vitest run src/lib/seed.test.ts`
Expected: FAIL — cannot find module `./seed`.

- [ ] **Step 3: Implement the seed**

Create `frontend/src/lib/seed.ts` (fresh copy each call so mocks stay isolated):
```ts
import type {
  Employee, LeaveRequest, LeaveBalance, PayrollRun, Payslip,
  OnboardingTask, Review, Role,
} from "./types";

export interface SeedData {
  employees: Employee[]; leaveRequests: LeaveRequest[]; leaveBalances: LeaveBalance[];
  payrollRuns: PayrollRun[]; payslips: Payslip[]; onboardingTasks: OnboardingTask[]; reviews: Review[];
}

export const DEMO_ACCOUNTS: { email: string; role: Role; employeeId: string }[] = [
  { email: "admin@hrms.demo", role: "admin", employeeId: "e1" },
  { email: "manager@hrms.demo", role: "manager", employeeId: "e2" },
  { email: "employee@hrms.demo", role: "employee", employeeId: "e3" },
];

export function createSeed(): SeedData {
  const employees: Employee[] = [
    { id: "e1", name: "Aisha Rahman", email: "admin@hrms.demo", phone: "011-1000", department: "HR", title: "HR Admin", managerId: null, startDate: "2022-01-10", status: "Active", baseSalary: 8000, role: "admin" },
    { id: "e2", name: "Ben Carter", email: "manager@hrms.demo", phone: "011-1001", department: "Engineering", title: "Engineering Manager", managerId: "e1", startDate: "2022-03-01", status: "Active", baseSalary: 9000, role: "manager" },
    { id: "e3", name: "Chloe Tan", email: "employee@hrms.demo", phone: "011-1002", department: "Engineering", title: "Software Engineer", managerId: "e2", startDate: "2024-06-15", status: "Active", baseSalary: 6000, role: "employee" },
    { id: "e4", name: "Daniel Lee", email: "daniel@hrms.demo", phone: "011-1003", department: "Engineering", title: "Software Engineer", managerId: "e2", startDate: "2023-09-01", status: "Active", baseSalary: 6200, role: "employee" },
    { id: "e5", name: "Elena Gomez", email: "elena@hrms.demo", phone: "011-1004", department: "Sales", title: "Sales Rep", managerId: "e1", startDate: "2023-02-20", status: "Active", baseSalary: 5500, role: "employee" },
    { id: "e6", name: "Farid Hassan", email: "farid@hrms.demo", phone: "011-1005", department: "Sales", title: "Sales Rep", managerId: "e1", startDate: "2025-05-05", status: "Active", baseSalary: 5500, role: "employee" },
  ];

  const leaveBalances: LeaveBalance[] = employees.flatMap((e) => [
    { employeeId: e.id, type: "Annual", entitlement: 16, used: 4 },
    { employeeId: e.id, type: "Sick", entitlement: 10, used: 1 },
    { employeeId: e.id, type: "Unpaid", entitlement: 0, used: 0 },
  ]);

  const leaveRequests: LeaveRequest[] = [
    { id: "lr1", employeeId: "e3", type: "Annual", startDate: "2026-08-03", endDate: "2026-08-05", days: 3, reason: "Family trip", status: "Pending", approverId: "e2", appliedOn: "2026-07-20" },
    { id: "lr2", employeeId: "e4", type: "Sick", startDate: "2026-07-10", endDate: "2026-07-10", days: 1, reason: "Flu", status: "Approved", approverId: "e2", appliedOn: "2026-07-09" },
    { id: "lr3", employeeId: "e5", type: "Annual", startDate: "2026-07-28", endDate: "2026-07-30", days: 3, reason: "Personal", status: "Pending", approverId: "e1", appliedOn: "2026-07-22" },
  ];

  const payrollRuns: PayrollRun[] = [
    { id: "pr1", period: "2026-06", runDate: "2026-06-28", headcount: 6, totalCost: 40200, status: "Completed" },
  ];
  const payslips: Payslip[] = employees.map((e, i) => ({
    id: `ps${i + 1}`, runId: "pr1", employeeId: e.id,
    basePay: e.baseSalary, allowances: 500, deductions: Math.round(e.baseSalary * 0.11),
    netPay: e.baseSalary + 500 - Math.round(e.baseSalary * 0.11),
  }));

  const onboardingTasks: OnboardingTask[] = [
    { id: "ob1", employeeId: "e6", taskName: "Submit documents", description: "Upload ID and bank details", dueDate: "2026-05-10", done: true },
    { id: "ob2", employeeId: "e6", taskName: "Complete profile", description: "Fill personal info", dueDate: "2026-05-10", done: true },
    { id: "ob3", employeeId: "e6", taskName: "Security training", description: "Finish the security module", dueDate: "2026-05-15", done: false },
    { id: "ob4", employeeId: "e6", taskName: "Meet the team", description: "Intro calls with the Sales team", dueDate: "2026-05-15", done: false },
  ];

  const reviews: Review[] = [
    { id: "rv1", employeeId: "e3", reviewerId: "e2", cycle: "2026-H1", ratings: { Quality: 4, Communication: 4, Ownership: 5 }, strengths: "Reliable and thorough.", improvements: "Speak up more in planning.", comments: "Strong half.", status: "Submitted" },
  ];

  return { employees, leaveRequests, leaveBalances, payrollRuns, payslips, onboardingTasks, reviews };
}
```

- [ ] **Step 4: Run it — expect pass**

Run: `npx vitest run src/lib/seed.test.ts`
Expected: PASS (2 tests).

- [ ] **Step 5: Commit**

```bash
git add frontend/src/lib/seed.ts frontend/src/lib/seed.test.ts
git commit -m "feat: add HRMS seed dataset and demo accounts"
```

---

### Task 6: API interface and mock implementation

**Files:**
- Create: `frontend/src/lib/api/types.ts`, `frontend/src/lib/api/mockApi.ts`, `frontend/src/lib/api/index.ts`, `frontend/src/lib/api/mockApi.test.ts`

**Interfaces:**
- Consumes: Tasks 4–5.
- Produces: `ApiClient` interface and `api` singleton with, for this foundation, `auth.login(email)`, `employees.list()`, `leave.listForApprover(approverId)`, and `leave.approve(id)`. Later module plans extend `ApiClient`. All methods return `Promise` with simulated latency.

- [ ] **Step 1: Write the failing test**

Create `frontend/src/lib/api/mockApi.test.ts`:
```ts
import { describe, it, expect, beforeEach } from "vitest";
import { createMockApi } from "./mockApi";
import type { ApiClient } from "./types";

let api: ApiClient;
beforeEach(() => { api = createMockApi(); });

describe("mockApi", () => {
  it("logs in a seeded account and resolves its role", async () => {
    const session = await api.auth.login("manager@hrms.demo");
    expect(session.role).toBe("manager");
  });

  it("rejects an unknown email", async () => {
    await expect(api.auth.login("nobody@hrms.demo")).rejects.toThrow();
  });

  it("approving a pending leave request flips its status", async () => {
    const pending = (await api.leave.listForApprover("e2")).find((r) => r.status === "Pending")!;
    const updated = await api.leave.approve(pending.id);
    expect(updated.status).toBe("Approved");
    const after = (await api.leave.listForApprover("e2")).find((r) => r.id === pending.id)!;
    expect(after.status).toBe("Approved");
  });
});
```

- [ ] **Step 2: Run it — expect failure**

Run: `npx vitest run src/lib/api/mockApi.test.ts`
Expected: FAIL — cannot find module `./mockApi`.

- [ ] **Step 3: Define the interface**

Create `frontend/src/lib/api/types.ts`:
```ts
import type { Employee, LeaveRequest, Role } from "@/lib/types";

export interface Session { email: string; role: Role; employeeId: string; }

export interface ApiClient {
  auth: { login(email: string): Promise<Session> };
  employees: { list(): Promise<Employee[]> };
  leave: {
    listForApprover(approverId: string): Promise<LeaveRequest[]>;
    approve(id: string): Promise<LeaveRequest>;
  };
}
```

- [ ] **Step 4: Implement the mock**

Create `frontend/src/lib/api/mockApi.ts`:
```ts
import { createSeed, DEMO_ACCOUNTS } from "@/lib/seed";
import type { ApiClient } from "./types";

const delay = <T>(value: T, ms = 200): Promise<T> =>
  new Promise((resolve) => setTimeout(() => resolve(value), ms));

export function createMockApi(): ApiClient {
  const db = createSeed();
  return {
    auth: {
      async login(email) {
        const acct = DEMO_ACCOUNTS.find((a) => a.email === email);
        if (!acct) throw new Error("Invalid credentials");
        return delay({ email: acct.email, role: acct.role, employeeId: acct.employeeId });
      },
    },
    employees: {
      list: () => delay([...db.employees]),
    },
    leave: {
      listForApprover: (approverId) =>
        delay(db.leaveRequests.filter((r) => r.approverId === approverId)),
      approve: (id) => {
        const req = db.leaveRequests.find((r) => r.id === id);
        if (!req) throw new Error("Not found");
        req.status = "Approved";
        return delay({ ...req });
      },
    },
  };
}
```

- [ ] **Step 5: Create the singleton selector**

Create `frontend/src/lib/api/index.ts`:
```ts
import { createMockApi } from "./mockApi";
import type { ApiClient } from "./types";

// When the Go backend lands, branch on import.meta.env here to return an httpApi.
export const api: ApiClient = createMockApi();
export type { ApiClient, Session } from "./types";
```

- [ ] **Step 6: Run it — expect pass**

Run: `npx vitest run src/lib/api/mockApi.test.ts`
Expected: PASS (3 tests).

- [ ] **Step 7: Commit**

```bash
git add frontend/src/lib/api/
git commit -m "feat: add swappable API interface with in-memory mock"
```

---

### Task 7: Auth context with mock login

**Files:**
- Create: `frontend/src/lib/auth/AuthContext.tsx`, `frontend/src/lib/auth/AuthContext.test.tsx`

**Interfaces:**
- Consumes: Task 6 `api`, Task 4 `Role`.
- Produces: `<AuthProvider>` and `useAuth(): { session, login(email), logout(), setRole(role) }`. `setRole` is the dev role-switcher — it swaps to that role's demo account.

- [ ] **Step 1: Write the failing test**

Create `frontend/src/lib/auth/AuthContext.test.tsx`:
```tsx
import { describe, it, expect } from "vitest";
import { renderHook, act, waitFor } from "@testing-library/react";
import { AuthProvider, useAuth } from "./AuthContext";

const wrapper = ({ children }: { children: React.ReactNode }) => <AuthProvider>{children}</AuthProvider>;

describe("useAuth", () => {
  it("starts logged out, logs in, then logs out", async () => {
    const { result } = renderHook(() => useAuth(), { wrapper });
    expect(result.current.session).toBeNull();
    await act(async () => { await result.current.login("employee@hrms.demo"); });
    await waitFor(() => expect(result.current.session?.role).toBe("employee"));
    act(() => result.current.logout());
    expect(result.current.session).toBeNull();
  });
});
```

- [ ] **Step 2: Run it — expect failure**

Run: `npx vitest run src/lib/auth/AuthContext.test.tsx`
Expected: FAIL — cannot find module `./AuthContext`.

- [ ] **Step 3: Implement the provider**

Create `frontend/src/lib/auth/AuthContext.tsx`:
```tsx
import { createContext, useContext, useState, type ReactNode } from "react";
import { api, type Session } from "@/lib/api";
import { DEMO_ACCOUNTS } from "@/lib/seed";
import type { Role } from "@/lib/types";

interface AuthValue {
  session: Session | null;
  login(email: string): Promise<void>;
  logout(): void;
  setRole(role: Role): Promise<void>;
}

const AuthContext = createContext<AuthValue | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [session, setSession] = useState<Session | null>(null);
  const login = async (email: string) => { setSession(await api.auth.login(email)); };
  const logout = () => setSession(null);
  const setRole = async (role: Role) => {
    const acct = DEMO_ACCOUNTS.find((a) => a.role === role);
    if (acct) setSession(await api.auth.login(acct.email));
  };
  return <AuthContext.Provider value={{ session, login, logout, setRole }}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthValue {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth must be used within AuthProvider");
  return ctx;
}
```

- [ ] **Step 4: Run it — expect pass**

Run: `npx vitest run src/lib/auth/AuthContext.test.tsx`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/lib/auth/AuthContext.tsx frontend/src/lib/auth/AuthContext.test.tsx
git commit -m "feat: add auth context with mock login and role switch"
```

---

### Task 8: Role-based navigation config and RoleGuard

**Files:**
- Create: `frontend/src/lib/nav.ts`, `frontend/src/lib/auth/RoleGuard.tsx`, `frontend/src/lib/nav.test.ts`, `frontend/src/lib/auth/RoleGuard.test.tsx`

**Interfaces:**
- Consumes: Task 4 `Role`, Task 7 `useAuth`.
- Produces: `navForRole(role): NavItem[]` where `NavItem = { label; path; icon }`; `<RoleGuard allow={Role[]}>` that renders children if the session role is allowed, else `<Navigate>` to the role's dashboard, else to `/login` when logged out.

- [ ] **Step 1: Write the failing nav test**

Create `frontend/src/lib/nav.test.ts`:
```ts
import { describe, it, expect } from "vitest";
import { navForRole } from "./nav";

describe("navForRole", () => {
  it("gives admin more items than employee and caps at 7", () => {
    expect(navForRole("admin").length).toBeGreaterThan(navForRole("employee").length);
    expect(navForRole("admin").length).toBeLessThanOrEqual(7);
  });
  it("every item has a unique path", () => {
    const paths = navForRole("admin").map((n) => n.path);
    expect(new Set(paths).size).toBe(paths.length);
  });
});
```

- [ ] **Step 2: Run it — expect failure**

Run: `npx vitest run src/lib/nav.test.ts`
Expected: FAIL — cannot find module `./nav`.

- [ ] **Step 3: Implement nav config**

Create `frontend/src/lib/nav.ts`:
```ts
import type { Role } from "./types";

export interface NavItem { label: string; path: string; icon: string; }

const NAV: Record<Role, NavItem[]> = {
  admin: [
    { label: "Dashboard", path: "/dashboard", icon: "layout-dashboard" },
    { label: "Employees", path: "/employees", icon: "users" },
    { label: "Leave", path: "/leave", icon: "calendar" },
    { label: "Attendance", path: "/attendance", icon: "clock" },
    { label: "Payroll", path: "/payroll", icon: "wallet" },
    { label: "Onboarding", path: "/onboarding", icon: "clipboard-check" },
    { label: "Settings", path: "/settings", icon: "settings" },
  ],
  manager: [
    { label: "Dashboard", path: "/dashboard", icon: "layout-dashboard" },
    { label: "Leave Approvals", path: "/leave", icon: "calendar" },
    { label: "Team Attendance", path: "/attendance", icon: "clock" },
    { label: "Team Reviews", path: "/reviews", icon: "star" },
  ],
  employee: [
    { label: "Dashboard", path: "/dashboard", icon: "layout-dashboard" },
    { label: "My Profile", path: "/profile", icon: "user" },
    { label: "My Leave", path: "/leave", icon: "calendar" },
    { label: "My Attendance", path: "/attendance", icon: "clock" },
    { label: "My Payslips", path: "/payslips", icon: "wallet" },
    { label: "My Onboarding", path: "/onboarding", icon: "clipboard-check" },
    { label: "My Reviews", path: "/reviews", icon: "star" },
  ],
};

export const navForRole = (role: Role): NavItem[] => NAV[role];
```

- [ ] **Step 4: Run it — expect pass**

Run: `npx vitest run src/lib/nav.test.ts`
Expected: PASS.

- [ ] **Step 5: Write the failing RoleGuard test**

Install router first: `npm install react-router-dom`.
Create `frontend/src/lib/auth/RoleGuard.test.tsx`:
```tsx
import { describe, it, expect } from "vitest";
import { render, screen, waitFor, act } from "@testing-library/react";
import { MemoryRouter, Routes, Route } from "react-router-dom";
import { AuthProvider, useAuth } from "./AuthContext";
import { RoleGuard } from "./RoleGuard";
import { useEffect } from "react";

function LoginAs({ role }: { role: "admin" | "manager" | "employee" }) {
  const { setRole } = useAuth();
  useEffect(() => { void setRole(role); }, [role, setRole]);
  return null;
}

describe("RoleGuard", () => {
  it("blocks a role that is not allowed", async () => {
    render(
      <AuthProvider>
        <MemoryRouter initialEntries={["/admin-only"]}>
          <LoginAs role="employee" />
          <Routes>
            <Route path="/admin-only" element={<RoleGuard allow={["admin"]}><div>SECRET</div></RoleGuard>} />
            <Route path="/dashboard" element={<div>DASH</div>} />
          </Routes>
        </MemoryRouter>
      </AuthProvider>,
    );
    await waitFor(() => expect(screen.getByText("DASH")).toBeInTheDocument());
    expect(screen.queryByText("SECRET")).not.toBeInTheDocument();
  });
});
```

- [ ] **Step 6: Run it — expect failure**

Run: `npx vitest run src/lib/auth/RoleGuard.test.tsx`
Expected: FAIL — cannot find module `./RoleGuard`.

- [ ] **Step 7: Implement RoleGuard**

Create `frontend/src/lib/auth/RoleGuard.tsx`:
```tsx
import { Navigate } from "react-router-dom";
import type { ReactNode } from "react";
import type { Role } from "@/lib/types";
import { useAuth } from "./AuthContext";

export function RoleGuard({ allow, children }: { allow: Role[]; children: ReactNode }) {
  const { session } = useAuth();
  if (!session) return <Navigate to="/login" replace />;
  if (!allow.includes(session.role)) return <Navigate to="/dashboard" replace />;
  return <>{children}</>;
}
```

- [ ] **Step 8: Run it — expect pass**

Run: `npx vitest run src/lib/auth/RoleGuard.test.tsx`
Expected: PASS.

- [ ] **Step 9: Commit**

```bash
git add frontend/src/lib/nav.ts frontend/src/lib/nav.test.ts frontend/src/lib/auth/RoleGuard.tsx frontend/src/lib/auth/RoleGuard.test.tsx
git commit -m "feat: add role nav config and RoleGuard route protection"
```

---

### Task 9: Install shadcn/ui and shared components

**Files:**
- Create: `frontend/components.json`, `frontend/src/components/ui/*` (generated), `frontend/src/lib/utils.ts`, `frontend/src/components/StatusChip.tsx`, `frontend/src/components/StatusChip.test.tsx`
- Create (no dedicated test, exercised by module plans): `KpiCard.tsx`, `PageHeader.tsx`, `EmptyState.tsx`, `SkeletonLoader.tsx`, `DataTable.tsx`

**Interfaces:**
- Consumes: Task 1 tokens, Task 4 `Status`/`statusVariant`.
- Produces: `<StatusChip status />`, `<KpiCard icon label value trend? />`, `<PageHeader title breadcrumb? actions? />`, `<EmptyState icon message cta? />`, `<SkeletonLoader rows? />`, `<DataTable columns rows />`.

- [ ] **Step 1: Initialize shadcn and add primitives**

```bash
npx shadcn@latest init -d
npx shadcn@latest add button input select dialog table tabs badge avatar toast progress
```
This creates `src/components/ui/*` and `src/lib/utils.ts` (the `cn` helper).

- [ ] **Step 2: Write the failing StatusChip test**

Create `frontend/src/components/StatusChip.test.tsx`:
```tsx
import { render, screen } from "@testing-library/react";
import { describe, it, expect } from "vitest";
import { StatusChip } from "./StatusChip";

describe("StatusChip", () => {
  it("renders the status label and success styling for Approved", () => {
    render(<StatusChip status="Approved" />);
    const chip = screen.getByText("Approved");
    expect(chip).toBeInTheDocument();
    expect(chip.className).toContain("text-success");
  });
});
```

- [ ] **Step 3: Run it — expect failure**

Run: `npx vitest run src/components/StatusChip.test.tsx`
Expected: FAIL — cannot find module `./StatusChip`.

- [ ] **Step 4: Implement StatusChip**

Create `frontend/src/components/StatusChip.tsx`:
```tsx
import { statusVariant, type Status } from "@/lib/types";
import { cn } from "@/lib/utils";

const STYLES: Record<string, string> = {
  success: "bg-success-bg text-success",
  warning: "bg-warning-bg text-warning",
  danger: "bg-danger-bg text-danger",
  info: "bg-info-bg text-info",
  neutral: "bg-border text-text-secondary",
};

export function StatusChip({ status }: { status: Status }) {
  return (
    <span className={cn("inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium", STYLES[statusVariant(status)])}>
      {status}
    </span>
  );
}
```

- [ ] **Step 5: Run it — expect pass**

Run: `npx vitest run src/components/StatusChip.test.tsx`
Expected: PASS.

- [ ] **Step 6: Implement the remaining shared components**

Create `frontend/src/components/PageHeader.tsx`:
```tsx
import type { ReactNode } from "react";

export function PageHeader({ title, breadcrumb, actions }: { title: string; breadcrumb?: string; actions?: ReactNode }) {
  return (
    <div className="flex items-center justify-between mb-6">
      <div>
        {breadcrumb && <p className="text-xs text-text-secondary">{breadcrumb}</p>}
        <h1 className="text-2xl font-semibold">{title}</h1>
      </div>
      {actions && <div className="flex gap-2">{actions}</div>}
    </div>
  );
}
```
Create `frontend/src/components/KpiCard.tsx`:
```tsx
import type { ReactNode } from "react";

export function KpiCard({ icon, label, value, trend }: { icon: ReactNode; label: string; value: string; trend?: string }) {
  return (
    <div className="bg-surface border border-border rounded-card p-5 shadow-sm">
      <div className="h-10 w-10 rounded-control bg-info-bg text-info flex items-center justify-center mb-3">{icon}</div>
      <p className="text-3xl font-bold">{value}</p>
      <p className="text-xs text-text-secondary mt-1">{label}{trend && <span className="ml-2 text-success">{trend}</span>}</p>
    </div>
  );
}
```
Create `frontend/src/components/EmptyState.tsx`:
```tsx
import type { ReactNode } from "react";

export function EmptyState({ icon, message, cta }: { icon: ReactNode; message: string; cta?: ReactNode }) {
  return (
    <div className="flex flex-col items-center justify-center py-16 text-center">
      <div className="text-text-secondary mb-3">{icon}</div>
      <p className="text-sm text-text-secondary mb-4">{message}</p>
      {cta}
    </div>
  );
}
```
Create `frontend/src/components/SkeletonLoader.tsx`:
```tsx
export function SkeletonLoader({ rows = 5 }: { rows?: number }) {
  return (
    <div className="space-y-2">
      {Array.from({ length: rows }).map((_, i) => (
        <div key={i} className="h-12 rounded-control bg-border/60 animate-pulse" />
      ))}
    </div>
  );
}
```
Create `frontend/src/components/DataTable.tsx`:
```tsx
import type { ReactNode } from "react";

export interface Column<T> { key: string; header: string; render: (row: T) => ReactNode; align?: "left" | "right"; }

export function DataTable<T extends { id: string }>({ columns, rows }: { columns: Column<T>[]; rows: T[] }) {
  return (
    <div className="bg-surface border border-border rounded-card overflow-hidden">
      <table className="w-full text-sm">
        <thead className="bg-background">
          <tr>
            {columns.map((c) => (
              <th key={c.key} className={`px-4 py-3 text-xs font-semibold text-text-secondary ${c.align === "right" ? "text-right" : "text-left"}`}>{c.header}</th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr key={row.id} className="border-t border-border hover:bg-background">
              {columns.map((c) => (
                <td key={c.key} className={`px-4 py-3 ${c.align === "right" ? "text-right" : "text-left"}`}>{c.render(row)}</td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
```
Add the status-tint utilities Tailwind needs to `tailwind.config.ts` colors (already defined as `success.bg` etc. in Task 1 — confirm `bg-success-bg`, `text-success` resolve; if using the `DEFAULT`/`bg` nesting, reference `bg-success-bg` and `text-success`).

- [ ] **Step 7: Verify type-check and tests pass**

Run: `npm run typecheck && npx vitest run src/components/`
Expected: PASS.

- [ ] **Step 8: Commit**

```bash
git add frontend/
git commit -m "feat: add shadcn primitives and shared HRMS components"
```

---

### Task 10: App shell, login page, and router

**Files:**
- Create: `frontend/src/app/Sidebar.tsx`, `frontend/src/app/Topbar.tsx`, `frontend/src/app/AppLayout.tsx`, `frontend/src/app/LoginPage.tsx`, `frontend/src/app/router.tsx`
- Modify: `frontend/src/main.tsx`, `frontend/src/App.tsx` (delete/replace)

**Interfaces:**
- Consumes: Tasks 6–9 (`api`, `useAuth`, `navForRole`, `RoleGuard`, shared components).
- Produces: a full app shell — `/login` outside the layout; authenticated routes wrapped by `AppLayout` (240px `Sidebar` + 64px `Topbar` with the dev role-switcher). A placeholder `/dashboard` renders per role, proving the whole seam end-to-end.

- [ ] **Step 1: Write the failing login flow test**

Create `frontend/src/app/LoginPage.test.tsx`:
```tsx
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, it, expect } from "vitest";
import { MemoryRouter } from "react-router-dom";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { AuthProvider } from "@/lib/auth/AuthContext";
import { AppRoutes } from "./router";

function renderApp() {
  const qc = new QueryClient();
  return render(
    <QueryClientProvider client={qc}>
      <AuthProvider>
        <MemoryRouter initialEntries={["/login"]}><AppRoutes /></MemoryRouter>
      </AuthProvider>
    </QueryClientProvider>,
  );
}

describe("login flow", () => {
  it("logs in as admin and lands on the dashboard shell", async () => {
    renderApp();
    await userEvent.type(screen.getByLabelText(/email/i), "admin@hrms.demo");
    await userEvent.type(screen.getByLabelText(/password/i), "demo");
    await userEvent.click(screen.getByRole("button", { name: /sign in/i }));
    await waitFor(() => expect(screen.getByText(/Dashboard/i)).toBeInTheDocument());
  });
});
```

- [ ] **Step 2: Run it — expect failure**

Run: `npx vitest run src/app/LoginPage.test.tsx`
Expected: FAIL — cannot find module `./router`.

- [ ] **Step 3: Install TanStack Query**

```bash
npm install @tanstack/react-query
```

- [ ] **Step 4: Build the Sidebar**

Create `frontend/src/app/Sidebar.tsx`:
```tsx
import { NavLink } from "react-router-dom";
import { useAuth } from "@/lib/auth/AuthContext";
import { navForRole } from "@/lib/nav";

export function Sidebar() {
  const { session, logout } = useAuth();
  if (!session) return null;
  return (
    <aside className="w-sidebar shrink-0 bg-surface border-r border-border flex flex-col h-screen fixed">
      <div className="h-topbar flex items-center px-6 font-semibold text-primary text-lg">HRMS</div>
      <nav className="flex-1 px-3 space-y-1">
        {navForRole(session.role).map((item) => (
          <NavLink key={item.path} to={item.path}
            className={({ isActive }) => `flex items-center gap-3 px-3 py-2 rounded-control text-sm ${isActive ? "bg-primary text-white" : "text-text-secondary hover:bg-background"}`}>
            {item.label}
          </NavLink>
        ))}
      </nav>
      <div className="p-4 border-t border-border">
        <p className="text-sm font-medium">{session.email}</p>
        <button onClick={logout} className="text-xs text-text-secondary hover:text-danger mt-1">Log out</button>
      </div>
    </aside>
  );
}
```

- [ ] **Step 5: Build the Topbar with the role-switcher**

Create `frontend/src/app/Topbar.tsx`:
```tsx
import { useAuth } from "@/lib/auth/AuthContext";
import type { Role } from "@/lib/types";

export function Topbar() {
  const { session, setRole } = useAuth();
  return (
    <header className="h-topbar border-b border-border bg-surface flex items-center justify-end px-6 gap-3">
      <label className="text-xs text-text-secondary">Demo role:</label>
      <select className="border border-border rounded-control text-sm px-2 py-1"
        value={session?.role} onChange={(e) => void setRole(e.target.value as Role)}>
        <option value="admin">Admin</option>
        <option value="manager">Manager</option>
        <option value="employee">Employee</option>
      </select>
    </header>
  );
}
```

- [ ] **Step 6: Build AppLayout**

Create `frontend/src/app/AppLayout.tsx`:
```tsx
import { Outlet, Navigate } from "react-router-dom";
import { useAuth } from "@/lib/auth/AuthContext";
import { Sidebar } from "./Sidebar";
import { Topbar } from "./Topbar";

export function AppLayout() {
  const { session } = useAuth();
  if (!session) return <Navigate to="/login" replace />;
  return (
    <div className="min-h-screen">
      <Sidebar />
      <div className="ml-sidebar">
        <Topbar />
        <main className="p-8 max-w-[1200px] mx-auto"><Outlet /></main>
      </div>
    </div>
  );
}
```

- [ ] **Step 7: Build the LoginPage**

Create `frontend/src/app/LoginPage.tsx`:
```tsx
import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { useAuth } from "@/lib/auth/AuthContext";

export function LoginPage() {
  const { login } = useAuth();
  const navigate = useNavigate();
  const [email, setEmail] = useState("");
  const [error, setError] = useState("");

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    try { await login(email); navigate("/dashboard"); }
    catch { setError("Invalid credentials"); }
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-background">
      <form onSubmit={onSubmit} className="w-[400px] bg-surface border border-border rounded-card p-8 shadow-sm space-y-4">
        <h1 className="text-xl font-semibold text-center">Sign in to HRMS</h1>
        {error && <p className="text-sm text-danger">{error}</p>}
        <div>
          <label htmlFor="email" className="text-sm font-medium">Email</label>
          <input id="email" value={email} onChange={(e) => setEmail(e.target.value)}
            className="w-full h-10 border border-border rounded-control px-3 mt-1" />
        </div>
        <div>
          <label htmlFor="password" className="text-sm font-medium">Password</label>
          <input id="password" type="password" className="w-full h-10 border border-border rounded-control px-3 mt-1" />
        </div>
        <button type="submit" className="w-full h-10 bg-primary text-white rounded-control font-medium">Sign in</button>
        <p className="text-xs text-text-secondary text-center">Demo: admin@hrms.demo / manager@hrms.demo / employee@hrms.demo</p>
      </form>
    </div>
  );
}
```

- [ ] **Step 8: Build the router with a placeholder dashboard**

Create `frontend/src/app/router.tsx`:
```tsx
import { Routes, Route, Navigate } from "react-router-dom";
import { AppLayout } from "./AppLayout";
import { LoginPage } from "./LoginPage";
import { PageHeader } from "@/components/PageHeader";

function DashboardPlaceholder() {
  return <PageHeader title="Dashboard" breadcrumb="Home" />;
}

export function AppRoutes() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route element={<AppLayout />}>
        <Route path="/dashboard" element={<DashboardPlaceholder />} />
      </Route>
      <Route path="*" element={<Navigate to="/dashboard" replace />} />
    </Routes>
  );
}
```

- [ ] **Step 9: Wire providers in main.tsx**

Replace `frontend/src/main.tsx`:
```tsx
import React from "react";
import ReactDOM from "react-dom/client";
import { BrowserRouter } from "react-router-dom";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { AuthProvider } from "@/lib/auth/AuthContext";
import { AppRoutes } from "@/app/router";
import "@/styles/index.css";

const qc = new QueryClient();

ReactDOM.createRoot(document.getElementById("root")!).render(
  <React.StrictMode>
    <QueryClientProvider client={qc}>
      <AuthProvider>
        <BrowserRouter><AppRoutes /></BrowserRouter>
      </AuthProvider>
    </QueryClientProvider>
  </React.StrictMode>,
);
```
Delete `frontend/src/App.tsx` and `frontend/src/App.test.tsx` (the smoke test is superseded by the login flow test).

- [ ] **Step 10: Run the login flow test — expect pass**

Run: `npx vitest run src/app/LoginPage.test.tsx`
Expected: PASS.

- [ ] **Step 11: Full pipeline check**

Run: `npm run lint && npm run typecheck && npm test && npm run build`
Expected: all green.

- [ ] **Step 12: Commit**

```bash
git add frontend/
git commit -m "feat: add app shell, login page, and role-aware router"
```

---

### Task 11: CD stubs and README

**Files:**
- Create: `frontend/Dockerfile`, `.github/workflows/deploy.yml`, `backend/README.md`, `README.md` (repo root)

**Interfaces:**
- Consumes: nothing new.
- Produces: documented deployment stubs and a backend placeholder so the monorepo structure is complete.

- [ ] **Step 1: Add the frontend Dockerfile**

Create `frontend/Dockerfile`:
```dockerfile
# Build
FROM node:20-alpine AS build
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY . .
RUN npm run build
# Serve
FROM nginx:alpine
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 80
```

- [ ] **Step 2: Add the deploy workflow stub**

Create `.github/workflows/deploy.yml`:
```yaml
name: Deploy
on:
  workflow_dispatch:
# TODO: fill in once a host is chosen (e.g. static host for frontend, container host for the Go API).
jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - run: echo "TODO: build image and deploy frontend + backend"
```

- [ ] **Step 3: Add placeholder docs**

Create `backend/README.md`:
```markdown
# HRMS Backend (Go) — placeholder

The Go API is built in a later phase. It will implement the same operations
the frontend's `ApiClient` interface (`frontend/src/lib/api/types.ts`) defines,
so the frontend swaps its mock for `httpApi` without screen changes.
```
Create repo-root `README.md`:
```markdown
# HRMS Monorepo

- `frontend/` — React + TypeScript app (Vite). See `frontend/README` for dev commands.
- `backend/` — Go API (placeholder).
- `docs/` — design spec and implementation plans.

Dev: `cd frontend && npm install && npm run dev`
```

- [ ] **Step 4: Commit**

```bash
git add frontend/Dockerfile .github/workflows/deploy.yml backend/README.md README.md
git commit -m "chore: add CD stubs, backend placeholder, and monorepo README"
```

---

## Self-Review

**Spec coverage (against `2026-07-25-hrms-frontend-design.md`):**
- §3 repo structure → Tasks 1, 11. ✓
- §4.1 routing/shell → Task 10. ✓
- §4.2 RBAC (`RoleGuard`, per-role nav) → Task 8. ✓
- §4.3 mock API seam → Task 6. ✓
- §4.4 TanStack Query + auth context → Tasks 7, 10. ✓
- §4.5 data model → Task 4. ✓
- §5 tokens → Task 1; shared components → Task 9. ✓
- §8 seed data → Task 5. ✓
- §9.1 CI → Task 3; §9.3 CD stub → Task 11. ✓
- Module screens (§6) → **deferred to per-module plans** (this is the foundation only). Documented at top of plan.

**Placeholder scan:** The only "TODO" strings are intentional content inside the deploy-stub file and backend README, which the spec (§9.3) explicitly calls stubs. No planning placeholders remain.

**Type consistency:** `ApiClient` shape in Task 6 matches usage in Tasks 7 (`api.auth.login`) and 10. `Session` fields (`email`, `role`, `employeeId`) are consistent across Tasks 6–10. `statusVariant` / `Status` consistent between Tasks 4 and 9. `navForRole` signature consistent between Tasks 8 and 10. `RoleGuard`'s `allow: Role[]` consistent Task 8 → future module plans.

**Follow-on plans (each its own file, built on this foundation):**
1. Dashboards (admin/manager/employee) + extends `ApiClient` with dashboard aggregates.
2. Employees module (list/add/edit/detail).
3. Attendance & Leave (request, approvals, admin, check in/out).
4. Payroll (run table, payslip detail, history).
5. Onboarding (checklists, admin tracker).
6. Performance Reviews (form, my reviews, acknowledge).
