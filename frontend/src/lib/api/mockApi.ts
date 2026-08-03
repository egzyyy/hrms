import { createSeed, DEMO_ACCOUNTS } from "@/lib/seed";
import type { Employee } from "@/lib/types";
import type { ApiClient, AttendanceToday, PerformanceRecord, PerformanceRating } from "./types";

const delay = <T>(value: T, ms = 200): Promise<T> =>
  new Promise((resolve) => setTimeout(() => resolve(value), ms));

function nowTime(): string {
  return new Date().toLocaleTimeString("en-GB", { hour: "2-digit", minute: "2-digit" });
}

function hoursBetween(a: string | null, b: string | null): number {
  if (!a || !b) return 0;
  const [ah, am] = a.split(":").map(Number);
  const [bh, bm] = b.split(":").map(Number);
  return Math.max(0, Math.round(((bh * 60 + bm - (ah * 60 + am)) / 60) * 10) / 10);
}

const ALLOWANCE = 500;
const deductionsFor = (base: number) => Math.round(base * 0.11);
const rangesOverlap = (aStart: string, aEnd: string, bStart: string, bEnd: string) =>
  aStart <= bEnd && bStart <= aEnd;
const daysInclusive = (start: string, end: string) =>
  Math.max(1, Math.round((Date.parse(end) - Date.parse(start)) / 86_400_000) + 1);

export function createMockApi(): ApiClient {
  const db = createSeed();
  const empById = () => new Map(db.employees.map((e) => [e.id, e]));
  // Per-session attendance state, keyed by employee id. Empty = not checked in.
  const attendance = new Map<string, AttendanceToday>();
  const attendanceFor = (employeeId: string): AttendanceToday =>
    attendance.get(employeeId) ?? { employeeId, checkedInAt: null, checkedOutAt: null };

  const buildAttendanceRows = (list: Employee[]) =>
    list.filter((e) => e.status === "Active").map((e, i) => {
      const onLeave = db.outTodayIds.includes(e.id);
      const live = attendance.get(e.id);
      const checkIn = onLeave ? null : live?.checkedInAt ?? `09:${String((i % 12) + 1).padStart(2, "0")}`;
      const checkOut = onLeave ? null : live?.checkedOutAt ?? null;
      return {
        employeeId: e.id, name: e.name, department: e.department,
        status: (onLeave ? "On-leave" : "Present") as "Present" | "Absent" | "On-leave",
        checkIn, checkOut, hours: hoursBetween(checkIn, checkOut),
      };
    });

  return {
    auth: {
      async login(email) {
        const acct = DEMO_ACCOUNTS.find((a) => a.email === email);
        if (!acct) throw new Error("Invalid credentials");
        const emp = db.employees.find((e) => e.id === acct.employeeId);
        return delay({ email: acct.email, role: acct.role, employeeId: acct.employeeId, name: emp?.name ?? acct.email });
      },
    },

    employees: {
      list: () => delay(db.employees.map((e) => ({ ...e }))),
      get: (id) => delay(db.employees.find((e) => e.id === id) ? { ...db.employees.find((e) => e.id === id)! } : undefined),
      create: (input) => {
        const id = `e${db.employees.length + 1}-${Date.now()}`;
        const emp: Employee = { id, status: "Active", ...input };
        db.employees.push(emp);
        return delay({ ...emp });
      },
      update: async (id, input) => {
        const emp = db.employees.find((e) => e.id === id);
        if (!emp) throw new Error("Not found");
        Object.assign(emp, input);
        return delay({ ...emp });
      },
      deactivate: async (id) => {
        const emp = db.employees.find((e) => e.id === id);
        if (!emp) throw new Error("Not found");
        emp.status = "Inactive";
        return delay({ ...emp });
      },
    },

    leave: {
      listForApprover: (approverId) =>
        delay(db.leaveRequests.filter((r) => r.approverId === approverId).map((r) => ({ ...r }))),
      teamRequests: (approverId) => {
        const by = empById();
        const mine = db.leaveRequests.filter((r) => r.approverId === approverId);
        return delay(
          mine.map((request) => {
            const emp = by.get(request.employeeId);
            const bal = db.leaveBalances.find((b) => b.employeeId === request.employeeId && b.type === request.type);
            const conflictCount = mine.filter(
              (o) => o.id !== request.id && o.employeeId !== request.employeeId &&
                (o.status === "Approved" || o.status === "Pending") &&
                rangesOverlap(request.startDate, request.endDate, o.startDate, o.endDate),
            ).length;
            return {
              request: { ...request }, employeeName: emp?.name ?? "Unknown", employeeDept: emp?.department ?? "",
              remaining: bal ? bal.entitlement - bal.used : 0, entitlement: bal?.entitlement ?? 0, conflictCount,
            };
          }),
        );
      },
      listAll: () => {
        const by = empById();
        return delay(
          db.leaveRequests.map((request) => {
            const emp = by.get(request.employeeId);
            return { request: { ...request }, employeeName: emp?.name ?? "Unknown", employeeDept: emp?.department ?? "" };
          }),
        );
      },
      myRequests: (employeeId) =>
        delay(db.leaveRequests.filter((r) => r.employeeId === employeeId)
          .sort((a, b) => b.appliedOn.localeCompare(a.appliedOn)).map((r) => ({ ...r }))),
      myBalances: (employeeId) =>
        delay(db.leaveBalances.filter((b) => b.employeeId === employeeId)
          .map((b) => ({ type: b.type, entitlement: b.entitlement, used: b.used, remaining: b.entitlement - b.used }))),
      request: (input) => {
        const emp = db.employees.find((e) => e.id === input.employeeId);
        const req = {
          id: `lr-${Date.now()}`, employeeId: input.employeeId, type: input.type,
          startDate: input.startDate, endDate: input.endDate, days: daysInclusive(input.startDate, input.endDate),
          reason: input.reason, status: "Pending" as const, approverId: emp?.managerId ?? "e1",
          appliedOn: new Date().toISOString().slice(0, 10),
        };
        db.leaveRequests.push(req);
        return delay({ ...req });
      },
      cancel: async (id) => {
        const idx = db.leaveRequests.findIndex((r) => r.id === id);
        if (idx === -1) throw new Error("Not found");
        db.leaveRequests.splice(idx, 1);
        return delay(undefined);
      },
      approve: async (id) => {
        const req = db.leaveRequests.find((r) => r.id === id);
        if (!req) throw new Error("Not found");
        req.status = "Approved";
        // Deduct the approved days from the employee's balance for that leave type.
        const bal = db.leaveBalances.find((b) => b.employeeId === req.employeeId && b.type === req.type);
        if (bal) bal.used = Math.min(bal.entitlement, bal.used + req.days);
        return delay({ ...req });
      },
      reject: async (id, note) => {
        const req = db.leaveRequests.find((r) => r.id === id);
        if (!req) throw new Error("Not found");
        req.status = "Rejected";
        if (note) req.note = note;
        return delay({ ...req });
      },
    },

    team: {
      members: (managerId) => delay(db.employees.filter((e) => e.managerId === managerId).map((e) => ({ ...e }))),
    },

    reviews: {
      listForReviewer: (reviewerId) => {
        const reports = db.employees.filter((e) => e.managerId === reviewerId);
        return delay(
          reports.map((employee) => {
            const past = db.reviews.filter((r) => r.employeeId === employee.id).sort((a, b) => b.cycle.localeCompare(a.cycle));
            return { employee: { ...employee }, lastReview: past[0] ? { ...past[0] } : null };
          }),
        );
      },
      create: (input) => {
        const review = { id: `rv${db.reviews.length + 1}-${Date.now()}`, status: "Submitted" as const, ...input };
        db.reviews.push(review);
        return delay({ ...review });
      },
      forEmployee: (employeeId) =>
        delay(db.reviews.filter((r) => r.employeeId === employeeId)
          .sort((a, b) => b.cycle.localeCompare(a.cycle)).map((r) => ({ ...r }))),
      acknowledge: async (id) => {
        const review = db.reviews.find((r) => r.id === id);
        if (!review) throw new Error("Not found");
        review.status = "Acknowledged";
        return delay({ ...review });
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

        const by = empById();
        const pending = db.leaveRequests.filter((r) => r.status === "Pending");
        const pendingLeave = pending.slice(0, 5).map((request) => {
          const emp = by.get(request.employeeId);
          return { request: { ...request }, employeeName: emp?.name ?? "Unknown", employeeDept: emp?.department ?? "" };
        });

        const onboarding = onboardingProgress(db, by);
        const lastPayrollCost = db.payrollRuns.length ? db.payrollRuns[db.payrollRuns.length - 1].totalCost : 0;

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
      listForToday: () => delay(buildAttendanceRows(db.employees)),
      listForTeam: (managerId) => delay(buildAttendanceRows(db.employees.filter((e) => e.managerId === managerId))),
      myMonth: (employeeId) => {
        const now = new Date();
        const year = now.getFullYear();
        const month = now.getMonth();
        const daysInMonth = new Date(year, month + 1, 0).getDate();
        const approved = db.leaveRequests.filter((r) => r.employeeId === employeeId && r.status === "Approved");
        const days = Array.from({ length: daysInMonth }, (_, i) => {
          const d = new Date(year, month, i + 1);
          const date = d.toISOString().slice(0, 10);
          const dow = d.getDay();
          if (dow === 0 || dow === 6) return { date, status: "Weekend" as const, hours: 0 };
          if (approved.some((r) => rangesOverlap(date, date, r.startDate, r.endDate))) return { date, status: "On-leave" as const, hours: 0 };
          return { date, status: "Present" as const, hours: 8 };
        });
        return delay(days);
      },
    },

    payroll: {
      draft: (period) => {
        const rows = db.employees
          .filter((e) => e.status === "Active")
          .map((e) => ({
            employeeId: e.id, name: e.name, base: e.baseSalary, allowances: ALLOWANCE,
            deductions: deductionsFor(e.baseSalary), net: e.baseSalary + ALLOWANCE - deductionsFor(e.baseSalary),
          }));
        const totalCost = rows.reduce((s, r) => s + r.base + r.allowances, 0);
        return delay({ period, rows, totalCost, alreadyRun: db.payrollRuns.some((r) => r.period === period) });
      },
      history: () => delay(db.payrollRuns.map((r) => ({ ...r })).sort((a, b) => b.period.localeCompare(a.period))),
      run: async (period) => {
        if (db.payrollRuns.some((r) => r.period === period)) throw new Error("Payroll already run for this period");
        const active = db.employees.filter((e) => e.status === "Active");
        const totalCost = active.reduce((s, e) => s + e.baseSalary + ALLOWANCE, 0);
        const run = {
          id: `pr${db.payrollRuns.length + 1}`, period,
          runDate: new Date().toISOString().slice(0, 10), headcount: active.length,
          totalCost, status: "Completed" as const,
        };
        db.payrollRuns.push(run);
        return delay({ ...run });
      },
      myPayslips: (employeeId) => {
        const runPeriod = new Map(db.payrollRuns.map((r) => [r.id, r.period]));
        return delay(
          db.payslips.filter((p) => p.employeeId === employeeId).map((p) => ({
            id: p.id, period: runPeriod.get(p.runId) ?? "—",
            basePay: p.basePay, allowances: p.allowances, deductions: p.deductions,
            netPay: p.netPay, gross: p.basePay + p.allowances,
          })),
        );
      },
    },

    onboarding: {
      newHires: () => delay(onboardingProgress(db, empById())),
      tasksFor: (employeeId) => delay(db.onboardingTasks.filter((t) => t.employeeId === employeeId).map((t) => ({ ...t }))),
      toggleTask: async (taskId) => {
        const task = db.onboardingTasks.find((t) => t.id === taskId);
        if (!task) throw new Error("Not found");
        task.done = !task.done;
        return delay({ ...task });
      },
    },

    policies: {
      list: () => delay(db.leavePolicies.map((p) => ({ ...p }))),
      update: async (type, entitlement) => {
        const p = db.leavePolicies.find((x) => x.type === type);
        if (!p) throw new Error("Not found");
        p.entitlement = entitlement;
        return delay({ ...p });
      },
    },

    performance: {
      list: () => delay(computePerformance(db)),
      get: (employeeId) => {
        const record = computePerformance(db).find((p) => p.employeeId === employeeId);
        if (!record) return delay(undefined);
        const reviews = db.reviews.filter((r) => r.employeeId === employeeId).map((r) => ({ ...r }));
        const recommendation = record.flagged
          ? "Schedule a 1:1. Address attendance and the concerns in the manager's review; agree on a short improvement plan and review next month."
          : record.rating === "Average"
            ? "On track with room to grow — set a stretch goal and check in next cycle."
            : "Performing well — recognise the contribution and keep growing responsibilities.";
        return delay({ ...record, reviews, recommendation });
      },
    },

    notifications: {
      list: (role, employeeId) => {
        const out: { id: string; text: string; when: string; unread: boolean }[] = [];
        if (role === "admin") {
          const pending = db.leaveRequests.filter((r) => r.status === "Pending").length;
          const onboarding = new Set(db.onboardingTasks.filter((t) => !t.done).map((t) => t.employeeId)).size;
          if (pending) out.push({ id: "n-a1", text: `${pending} leave request(s) awaiting review`, when: "just now", unread: true });
          if (onboarding) out.push({ id: "n-a2", text: `${onboarding} new hire(s) still onboarding`, when: "1h ago", unread: true });
          for (const p of computePerformance(db).filter((p) => p.flagged && p.hasManagerReport)) {
            out.push({ id: `n-perf-${p.employeeId}`, text: `${p.name}'s performance needs attention (manager review)`, when: "today", unread: true });
          }
          out.push({ id: "n-a3", text: "Payroll for 2026-07 is ready to run", when: "Today", unread: false });
        } else if (role === "manager") {
          const myPending = db.leaveRequests.filter((r) => r.approverId === employeeId && r.status === "Pending").length;
          const reports = db.employees.filter((e) => e.managerId === employeeId);
          const noReview = reports.filter((e) => !db.reviews.some((r) => r.employeeId === e.id)).length;
          if (myPending) out.push({ id: "n-m1", text: `${myPending} leave request(s) from your team`, when: "just now", unread: true });
          if (noReview) out.push({ id: "n-m2", text: `Reviews due for ${noReview} direct report(s)`, when: "2h ago", unread: true });
        } else {
          for (const r of db.leaveRequests.filter((r) => r.employeeId === employeeId && r.status !== "Pending").slice(0, 3)) {
            out.push({ id: `n-e-${r.id}`, text: `Your ${r.type} leave was ${r.status.toLowerCase()}`, when: "recently", unread: r.status === "Approved" || r.status === "Rejected" });
          }
          if (db.reviews.some((r) => r.employeeId === employeeId && r.status === "Submitted")) {
            out.push({ id: "n-e-rev", text: "You have a performance review to acknowledge", when: "1d ago", unread: true });
          }
        }
        return delay(out);
      },
    },

    ai: {
      // The mock has no real AI backend, so it returns a canned reply. The live
      // assistant only works against the Go backend (createHttpApi).
      ask: (_question: string) =>
        delay({ answer: "The AI assistant is only available when connected to the live backend." }),
    },
  };
}

function computePerformance(db: ReturnType<typeof createSeed>): PerformanceRecord[] {
  return db.employees
    .filter((e) => e.status === "Active")
    .map((e) => {
      const revs = db.reviews.filter((r) => r.employeeId === e.id);
      const ratingVals = revs.flatMap((r) => Object.values(r.ratings));
      const workScore = ratingVals.length ? Math.round((ratingVals.reduce((s, n) => s + n, 0) / ratingVals.length) * 20) : 72;
      const attendanceScore = db.attendanceRates[e.id] ?? 96;
      const overallScore = Math.round(0.5 * attendanceScore + 0.5 * workScore);
      const rating: PerformanceRating = overallScore >= 75 ? "Good" : overallScore >= 62 ? "Average" : "Needs attention";
      const latest = revs.slice().sort((a, b) => b.cycle.localeCompare(a.cycle))[0];
      return {
        employeeId: e.id, name: e.name, department: e.department, title: e.title,
        attendanceScore, workScore, overallScore, rating,
        hasManagerReport: revs.length > 0, flagged: rating === "Needs attention",
        managerComment: latest?.comments ?? "",
      };
    })
    .sort((a, b) => a.overallScore - b.overallScore);
}

function onboardingProgress(db: ReturnType<typeof createSeed>, by: Map<string, Employee>) {
  const byEmp = new Map<string, { done: number; total: number }>();
  for (const t of db.onboardingTasks) {
    const cur = byEmp.get(t.employeeId) ?? { done: 0, total: 0 };
    cur.total += 1;
    if (t.done) cur.done += 1;
    byEmp.set(t.employeeId, cur);
  }
  return [...byEmp.entries()]
    .map(([employeeId, { done, total }]) => {
      const emp = by.get(employeeId);
      return {
        employeeId, name: emp?.name ?? "Unknown", title: emp?.title ?? "",
        done, total, pct: total ? Math.round((done / total) * 100) : 0,
      };
    })
    .sort((a, b) => b.pct - a.pct);
}
