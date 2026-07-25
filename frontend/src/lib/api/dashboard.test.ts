import { describe, it, expect, beforeEach } from "vitest";
import { createMockApi } from "./mockApi";
import type { ApiClient } from "./types";

let api: ApiClient;
beforeEach(() => { api = createMockApi(); });

describe("dashboard.admin", () => {
  it("aggregates headcount by department to the full active roster", async () => {
    const d = await api.dashboard.admin();
    expect(d.totalEmployees).toBe(48);
    const sum = d.headcountByDept.reduce((s, x) => s + x.count, 0);
    expect(sum).toBe(48);
    expect(d.headcountByDept.find((x) => x.department === "Engineering")?.count).toBe(18);
  });

  it("counts all pending leave and caps the visible list at 5", async () => {
    const d = await api.dashboard.admin();
    expect(d.pendingLeaveCount).toBeGreaterThanOrEqual(4);
    expect(d.pendingLeave.length).toBeLessThanOrEqual(5);
    expect(d.pendingLeave.every((p) => p.request.status === "Pending")).toBe(true);
  });

  it("reports present-today as a percentage and onboarding progress with pct", async () => {
    const d = await api.dashboard.admin();
    expect(d.presentTodayPct).toBeGreaterThan(0);
    expect(d.presentTodayPct).toBeLessThanOrEqual(100);
    expect(d.onboarding.length).toBeGreaterThan(0);
    expect(d.onboarding.every((o) => o.pct >= 0 && o.pct <= 100)).toBe(true);
  });
});

describe("dashboard.self", () => {
  it("returns balances with remaining days and onboarding counts for the employee", async () => {
    const d = await api.dashboard.self("e3");
    const annual = d.leaveBalances.find((b) => b.type === "Annual")!;
    expect(annual.remaining).toBe(annual.entitlement - annual.used);
    expect(d.onboarding).toEqual({ done: 4, total: 6 });
    expect(d.recentLeave.length).toBeLessThanOrEqual(5);
  });
});

describe("attendance", () => {
  it("starts not checked in, then check-in persists for the day", async () => {
    expect((await api.attendance.today("e3")).checkedInAt).toBeNull();
    const after = await api.attendance.checkIn("e3");
    expect(after.checkedInAt).not.toBeNull();
    expect((await api.attendance.today("e3")).checkedInAt).toBe(after.checkedInAt);
  });
});
