import { createSeed, DEMO_ACCOUNTS } from "@/lib/seed";
import type { ApiClient, AttendanceToday } from "./types";

const delay = <T>(value: T, ms = 200): Promise<T> =>
  new Promise((resolve) => setTimeout(() => resolve(value), ms));

function nowTime(): string {
  return new Date().toLocaleTimeString("en-GB", { hour: "2-digit", minute: "2-digit" });
}

export function createMockApi(): ApiClient {
  const db = createSeed();
  // Per-session attendance state, keyed by employee id. Empty = not checked in.
  const attendance = new Map<string, AttendanceToday>();
  const attendanceFor = (employeeId: string): AttendanceToday =>
    attendance.get(employeeId) ?? { employeeId, checkedInAt: null, checkedOutAt: null };

  return {
    auth: {
      async login(email) {
        const acct = DEMO_ACCOUNTS.find((a) => a.email === email);
        if (!acct) throw new Error("Invalid credentials");
        return delay({ email: acct.email, role: acct.role, employeeId: acct.employeeId });
      },
    },
    employees: {
      list: () => delay(db.employees.map((e) => ({ ...e }))),
    },
    leave: {
      listForApprover: (approverId) =>
        delay(db.leaveRequests.filter((r) => r.approverId === approverId).map((r) => ({ ...r }))),
      approve: async (id) => {
        const req = db.leaveRequests.find((r) => r.id === id);
        if (!req) throw new Error("Not found");
        req.status = "Approved";
        return delay({ ...req });
      },
      reject: async (id) => {
        const req = db.leaveRequests.find((r) => r.id === id);
        if (!req) throw new Error("Not found");
        req.status = "Rejected";
        return delay({ ...req });
      },
    },
    dashboard: {
      admin: () => {
        const active = db.employees.filter((e) => e.status === "Active");
        const byDept = new Map<string, number>();
        for (const e of active) byDept.set(e.department, (byDept.get(e.department) ?? 0) + 1);
        const headcountByDept = [...byDept.entries()]
          .map(([department, count]) => ({ department, count }))
          .sort((a, b) => b.count - a.count);

        const present = active.filter((e) => !db.outTodayIds.includes(e.id)).length;
        const presentTodayPct = active.length ? Math.round((present / active.length) * 100) : 0;

        const empById = new Map(db.employees.map((e) => [e.id, e]));
        const pending = db.leaveRequests.filter((r) => r.status === "Pending");
        const pendingLeave = pending.slice(0, 5).map((request) => {
          const emp = empById.get(request.employeeId);
          return { request: { ...request }, employeeName: emp?.name ?? "Unknown", employeeDept: emp?.department ?? "" };
        });

        const byEmp = new Map<string, { done: number; total: number }>();
        for (const t of db.onboardingTasks) {
          const cur = byEmp.get(t.employeeId) ?? { done: 0, total: 0 };
          cur.total += 1;
          if (t.done) cur.done += 1;
          byEmp.set(t.employeeId, cur);
        }
        const onboarding = [...byEmp.entries()]
          .map(([employeeId, { done, total }]) => {
            const emp = empById.get(employeeId);
            return {
              employeeId, name: emp?.name ?? "Unknown", title: emp?.title ?? "",
              done, total, pct: total ? Math.round((done / total) * 100) : 0,
            };
          })
          .sort((a, b) => b.pct - a.pct);

        const lastPayrollCost = db.payrollRuns.length
          ? db.payrollRuns[db.payrollRuns.length - 1].totalCost
          : 0;

        return delay({
          totalEmployees: active.length,
          pendingLeaveCount: pending.length,
          presentTodayPct,
          lastPayrollCost,
          headcountByDept,
          pendingLeave,
          onboarding,
          recentActivity: db.activity.map((a) => ({ ...a })),
        });
      },
      self: (employeeId) => {
        const emp = db.employees.find((e) => e.id === employeeId);
        const leaveBalances = db.leaveBalances
          .filter((b) => b.employeeId === employeeId)
          .map((b) => ({ type: b.type, entitlement: b.entitlement, used: b.used, remaining: b.entitlement - b.used }));
        const tasks = db.onboardingTasks.filter((t) => t.employeeId === employeeId);
        const recentLeave = db.leaveRequests
          .filter((r) => r.employeeId === employeeId)
          .sort((a, b) => b.appliedOn.localeCompare(a.appliedOn))
          .slice(0, 5)
          .map((r) => ({ ...r }));

        return delay({
          name: emp?.name ?? "there",
          today: new Date().toLocaleDateString("en-GB", { weekday: "long", day: "numeric", month: "short" }),
          attendance: attendanceFor(employeeId),
          leaveBalances,
          onboarding: { done: tasks.filter((t) => t.done).length, total: tasks.length },
          recentLeave,
          holidays: db.holidays.map((h) => ({ ...h })),
        });
      },
    },
    attendance: {
      today: (employeeId) => delay({ ...attendanceFor(employeeId) }),
      checkIn: (employeeId) => {
        const cur = attendanceFor(employeeId);
        const next = { ...cur, checkedInAt: cur.checkedInAt ?? nowTime() };
        attendance.set(employeeId, next);
        return delay({ ...next });
      },
      checkOut: (employeeId) => {
        const cur = attendanceFor(employeeId);
        const next = { ...cur, checkedOutAt: cur.checkedOutAt ?? nowTime() };
        attendance.set(employeeId, next);
        return delay({ ...next });
      },
    },
  };
}
