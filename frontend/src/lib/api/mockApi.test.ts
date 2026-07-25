import { describe, it, expect, beforeEach } from "vitest";
import { createMockApi } from "./mockApi";
import type { ApiClient } from "./types";

let api: ApiClient;
beforeEach(() => { api = createMockApi(); });

describe("mockApi", () => {
  it("logs in a seeded account and resolves its role", async () => {
    const session = await api.auth.login("manager@hrms.demo");
    expect(session.role).toBe("manager");
  });

  it("rejects an unknown email", async () => {
    await expect(api.auth.login("nobody@hrms.demo")).rejects.toThrow();
  });

  it("approving a pending leave request flips its status", async () => {
    const pending = (await api.leave.listForApprover("e2")).find((r) => r.status === "Pending")!;
    const updated = await api.leave.approve(pending.id);
    expect(updated.status).toBe("Approved");
    const after = (await api.leave.listForApprover("e2")).find((r) => r.id === pending.id)!;
    expect(after.status).toBe("Approved");
  });

  it("rejects approving a non-existent request", async () => {
    await expect(api.leave.approve("does-not-exist")).rejects.toThrow();
  });
});
