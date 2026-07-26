import { describe, it, expect, beforeEach } from "vitest";
import { createMockApi } from "./mockApi";
import type { ApiClient } from "./types";

let api: ApiClient;
beforeEach(() => { api = createMockApi(); });

describe("performance.list", () => {
  it("scores every active employee and sorts the weakest first", async () => {
    const list = await api.performance.list();
    expect(list.length).toBeGreaterThan(0);
    // sorted ascending by overall — first is the lowest
    expect(list[0].overallScore).toBeLessThanOrEqual(list[list.length - 1].overallScore);
    // e4 has poor attendance (66) + a low manager review → Needs attention, flagged
    const e4 = list.find((p) => p.employeeId === "e4")!;
    expect(e4.rating).toBe("Needs attention");
    expect(e4.flagged).toBe(true);
    expect(e4.hasManagerReport).toBe(true);
    // e3 has strong reviews + good attendance → Good
    expect(list.find((p) => p.employeeId === "e3")!.rating).toBe("Good");
  });
});

describe("performance.get", () => {
  it("returns the manager reviews and a recommendation for an individual", async () => {
    const detail = await api.performance.get("e4");
    expect(detail).toBeDefined();
    expect(detail!.reviews.length).toBeGreaterThan(0);
    expect(detail!.recommendation.length).toBeGreaterThan(0);
    expect(detail!.attendanceScore).toBe(66);
  });
});

describe("admin notification for flagged performers", () => {
  it("notifies the admin about a flagged individual with a manager report", async () => {
    const n = await api.notifications.list("admin", "e1");
    expect(n.some((x) => /Daniel Lee/.test(x.text) && /performance/i.test(x.text) && x.unread)).toBe(true);
  });
});
