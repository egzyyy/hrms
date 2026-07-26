import { describe, it, expect, beforeEach } from "vitest";
import { createMockApi } from "./mockApi";
import type { ApiClient } from "./types";

let api: ApiClient;
beforeEach(() => { api = createMockApi(); });

describe("employee leave flow", () => {
  it("requests leave with computed days and it appears as Pending in my requests", async () => {
    const created = await api.leave.request({ employeeId: "e3", type: "Annual", startDate: "2026-08-10", endDate: "2026-08-12", reason: "Trip" });
    expect(created.days).toBe(3);
    expect(created.status).toBe("Pending");
    expect(created.approverId).toBe("e2"); // e3's manager
    const mine = await api.leave.myRequests("e3");
    expect(mine.some((r) => r.id === created.id)).toBe(true);
  });

  it("cancels a pending request so it leaves the list", async () => {
    const created = await api.leave.request({ employeeId: "e3", type: "Sick", startDate: "2026-08-01", endDate: "2026-08-01", reason: "Cold" });
    await api.leave.cancel(created.id);
    const mine = await api.leave.myRequests("e3");
    expect(mine.some((r) => r.id === created.id)).toBe(false);
  });

  it("deducts the balance when a request is approved", async () => {
    const before = (await api.leave.myBalances("e3")).find((b) => b.type === "Annual")!;
    await api.leave.approve("lr1"); // e3 Annual, 3 days
    const after = (await api.leave.myBalances("e3")).find((b) => b.type === "Annual")!;
    expect(after.used).toBe(before.used + 3);
    expect(after.remaining).toBe(before.remaining - 3);
  });
});

describe("attendance.myMonth", () => {
  it("returns one row per day of the current month with weekends flagged", async () => {
    const days = await api.attendance.myMonth("e3");
    const now = new Date();
    const inMonth = new Date(now.getFullYear(), now.getMonth() + 1, 0).getDate();
    expect(days.length).toBe(inMonth);
    expect(days.some((d) => d.status === "Weekend")).toBe(true);
  });
});

describe("employee reviews", () => {
  it("lists the employee's reviews and acknowledges one", async () => {
    const mine = await api.reviews.forEmployee("e3");
    expect(mine.length).toBeGreaterThan(0);
    const ack = await api.reviews.acknowledge(mine[0].id);
    expect(ack.status).toBe("Acknowledged");
    const after = await api.reviews.forEmployee("e3");
    expect(after.find((r) => r.id === mine[0].id)?.status).toBe("Acknowledged");
  });
});
