import { describe, it, expect, beforeEach } from "vitest";
import { createMockApi } from "./mockApi";
import type { ApiClient } from "./types";

let api: ApiClient;
beforeEach(() => { api = createMockApi(); });

describe("leave.teamRequests", () => {
  it("returns the approver's requests enriched with name and remaining balance", async () => {
    const items = await api.leave.teamRequests("e2");
    expect(items.length).toBeGreaterThan(0);
    expect(items.every((i) => i.request.approverId === "e2")).toBe(true);
    expect(items.every((i) => i.employeeName.length > 0)).toBe(true);
    expect(items.every((i) => i.entitlement >= i.remaining)).toBe(true);
  });
});

describe("leave.reject with note", () => {
  it("stores the rejection note on the request", async () => {
    const updated = await api.leave.reject("lr1", "Coverage needed that week");
    expect(updated.status).toBe("Rejected");
    expect(updated.note).toBe("Coverage needed that week");
  });
});

describe("attendance.listForTeam", () => {
  it("returns only the manager's direct reports", async () => {
    const rows = await api.attendance.listForTeam("e2");
    const members = await api.team.members("e2");
    const memberIds = new Set(members.map((m) => m.id));
    expect(rows.length).toBeGreaterThan(0);
    expect(rows.every((r) => memberIds.has(r.employeeId))).toBe(true);
  });
});

describe("payroll.myPayslips", () => {
  it("returns the employee's own payslips with period and gross", async () => {
    const slips = await api.payroll.myPayslips("e2");
    expect(slips.length).toBeGreaterThan(0);
    expect(slips.every((s) => s.period.length > 0)).toBe(true);
    expect(slips.every((s) => s.gross === s.basePay + s.allowances)).toBe(true);
  });
});

describe("reviews", () => {
  it("lists direct reports as review targets", async () => {
    const targets = await api.reviews.listForReviewer("e2");
    expect(targets.length).toBeGreaterThan(0);
    expect(targets.every((t) => t.employee.managerId === "e2")).toBe(true);
  });

  it("creates a submitted review that then appears as the target's last review", async () => {
    const created = await api.reviews.create({
      employeeId: "e4", reviewerId: "e2", cycle: "2026-H2",
      ratings: { Quality: 4, Communication: 5, Ownership: 4 },
      strengths: "Great", improvements: "None", comments: "Solid",
    });
    expect(created.status).toBe("Submitted");
    const targets = await api.reviews.listForReviewer("e2");
    expect(targets.find((t) => t.employee.id === "e4")?.lastReview?.cycle).toBe("2026-H2");
  });
});
