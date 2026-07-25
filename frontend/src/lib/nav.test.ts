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
