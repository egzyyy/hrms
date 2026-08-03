import type {
  Employee, LeaveRequest, OnboardingTask, PayrollRun, LeavePolicy, Review, Notification, Role,
} from "@/lib/types";
import type {
  ApiClient, Session, EmployeeInput, LeaveRequestInput, ReviewInput,
  SelfLeaveBalance, TeamLeaveItem, LeaveWithEmployee, ReviewTarget,
  AdminDashboardData, SelfDashboardData, AttendanceToday, AttendanceRow, AttendanceDay,
  PayrollDraft, MyPayslip, OnboardingProgress, PerformanceRecord, PerformanceDetail,
} from "./types";
import { getToken, setToken } from "./token";

const BASE = (import.meta.env.VITE_API_URL as string | undefined) ?? "http://localhost:8080/api";

interface RequestOptions {
  method?: string;
  body?: unknown;
  /** When true, a 404 resolves to undefined instead of throwing (for `get`). */
  notFoundUndefined?: boolean;
}

async function request<T>(path: string, opts: RequestOptions = {}): Promise<T> {
  const headers: Record<string, string> = {};
  const token = getToken();
  if (token) headers.Authorization = `Bearer ${token}`;
  if (opts.body !== undefined) headers["Content-Type"] = "application/json";

  const res = await fetch(BASE + path, {
    method: opts.method ?? "GET",
    headers,
    body: opts.body !== undefined ? JSON.stringify(opts.body) : undefined,
  });

  if (opts.notFoundUndefined && res.status === 404) return undefined as T;
  if (res.status === 204) return undefined as T;

  const text = await res.text();
  const data = text ? JSON.parse(text) : undefined;
  if (!res.ok) {
    throw new Error((data && data.error) || `Request failed (${res.status})`);
  }
  return data as T;
}

const get = <T>(path: string) => request<T>(path);
const post = <T>(path: string, body?: unknown) => request<T>(path, { method: "POST", body });
const patch = <T>(path: string, body?: unknown) => request<T>(path, { method: "PATCH", body });
const del = (path: string) => request<void>(path, { method: "DELETE" });
const enc = encodeURIComponent;

/**
 * Real backend client. Self/manager-scoped ids passed by callers are ignored —
 * the server derives the actor from the JWT (the "/me" rule).
 */
export function createHttpApi(): ApiClient {
  return {
    auth: {
      async login(email: string, password?: string): Promise<Session> {
        const res = await post<Session & { token: string }>("/auth/login", { email, password });
        setToken(res.token);
        return { email: res.email, role: res.role, employeeId: res.employeeId, name: res.name };
      },
    },

    employees: {
      list: () => get<Employee[]>("/employees"),
      get: (id) => request<Employee | undefined>("/employees/" + enc(id), { notFoundUndefined: true }),
      create: (input: EmployeeInput) => post<Employee>("/employees", input),
      update: (id, input) => patch<Employee>("/employees/" + enc(id), input),
      deactivate: (id) => post<Employee>("/employees/" + enc(id) + "/deactivate"),
    },

    leave: {
      listForApprover: () => get<LeaveRequest[]>("/leave/approver"),
      teamRequests: () => get<TeamLeaveItem[]>("/leave/team"),
      listAll: () => get<LeaveWithEmployee[]>("/leave"),
      myRequests: () => get<LeaveRequest[]>("/me/leave"),
      myBalances: () => get<SelfLeaveBalance[]>("/me/leave/balances"),
      request: (input: LeaveRequestInput) => post<LeaveRequest>("/leave", input),
      cancel: (id) => del("/leave/" + enc(id)),
      approve: (id) => post<LeaveRequest>("/leave/" + enc(id) + "/approve"),
      reject: (id, note) => post<LeaveRequest>("/leave/" + enc(id) + "/reject", { note }),
    },

    team: {
      members: () => get<Employee[]>("/team"),
    },

    reviews: {
      listForReviewer: () => get<ReviewTarget[]>("/reviews/reviewer"),
      create: (input: ReviewInput) => post<Review>("/reviews", input),
      forEmployee: (employeeId) => get<Review[]>("/employees/" + enc(employeeId) + "/reviews"),
      acknowledge: (id) => post<Review>("/reviews/" + enc(id) + "/acknowledge"),
    },

    dashboard: {
      admin: () => get<AdminDashboardData>("/dashboard/admin"),
      self: () => get<SelfDashboardData>("/me/dashboard"),
    },

    attendance: {
      today: () => get<AttendanceToday>("/me/attendance/today"),
      checkIn: () => post<AttendanceToday>("/me/attendance/check-in"),
      checkOut: () => post<AttendanceToday>("/me/attendance/check-out"),
      listForToday: () => get<AttendanceRow[]>("/attendance/today"),
      listForTeam: () => get<AttendanceRow[]>("/attendance/team"),
      myMonth: () => get<AttendanceDay[]>("/me/attendance/month"),
    },

    payroll: {
      draft: (period) => get<PayrollDraft>("/payroll/draft?period=" + enc(period)),
      history: () => get<PayrollRun[]>("/payroll"),
      run: (period) => post<PayrollRun>("/payroll/run", { period }),
      myPayslips: () => get<MyPayslip[]>("/me/payslips"),
    },

    onboarding: {
      newHires: () => get<OnboardingProgress[]>("/onboarding"),
      tasksFor: (employeeId) => get<OnboardingTask[]>("/employees/" + enc(employeeId) + "/onboarding"),
      toggleTask: (taskId) => post<OnboardingTask>("/onboarding/tasks/" + enc(taskId) + "/toggle"),
    },

    policies: {
      list: () => get<LeavePolicy[]>("/policies"),
      update: (type, entitlement) => patch<LeavePolicy>("/policies/" + enc(type), { entitlement }),
    },

    performance: {
      list: () => get<PerformanceRecord[]>("/performance"),
      get: (employeeId) => request<PerformanceDetail | undefined>("/performance/" + enc(employeeId), { notFoundUndefined: true }),
    },

    notifications: {
      list: (_role: Role, _employeeId: string) => get<Notification[]>("/me/notifications"),
    },

    ai: {
      ask: (question: string) => post<{ answer: string }>("/ai/ask", { question }),
    },
  };
}
