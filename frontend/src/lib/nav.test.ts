import { describe, it, expect } from "vitest";
import { navForRole } from "./nav";

describe("navForRole", () => {
  it("caps every role at 7 items and gives each a non-empty menu", () => {
    for (const role of ["admin", "manager", "employee"] as const) {
      const items = navForRole(role);
      expect(items.length).toBeGreaterThan(0);
      expect(items.length).toBeLessThanOrEqual(7);
    }
  });

  it("exposes admin-only destinations that employees never see", () => {
    const employeePaths = new Set(navForRole("employee").map((n) => n.path));
    const adminPaths = navForRole("admin").map((n) => n.path);
    expect(adminPaths).toContain("/employees");
    expect(adminPaths).toContain("/payroll");
    expect(employeePaths.has("/employees")).toBe(false);
    expect(employeePaths.has("/payroll")).toBe(false);
  });

  it("gives every item in a role a unique path", () => {
    const paths = navForRole("admin").map((n) => n.path);
    expect(new Set(paths).size).toBe(paths.length);
  });
});
