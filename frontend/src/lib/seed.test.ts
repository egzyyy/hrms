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
