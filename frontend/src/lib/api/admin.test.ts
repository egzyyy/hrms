import { describe, it, expect, beforeEach } from "vitest";
import { createMockApi } from "./mockApi";
import type { ApiClient, EmployeeInput } from "./types";

let api: ApiClient;
beforeEach(() => { api = createMockApi(); });

const NEW_EMP: EmployeeInput = {
  name: "Test Person", email: "test@hrms.demo", phone: "011-9999", department: "Engineering",
  title: "Engineer", managerId: "e2", startDate: "2026-07-01", baseSalary: 6000, role: "employee",
};

describe("employees admin ops", () => {
  it("creates an employee that then appears in the list as Active", async () => {
    const before = (await api.employees.list()).length;
    const created = await api.employees.create(NEW_EMP);
    expect(created.status).toBe("Active");
    const list = await api.employees.list();
    expect(list.length).toBe(before + 1);
    expect(list.find((e) => e.id === created.id)?.name).toBe("Test Person");
  });

  it("deactivating flips status to Inactive and persists", async () => {
    const updated = await api.employees.deactivate("e4");
    expect(updated.status).toBe("Inactive");
    const list = await api.employees.list();
    expect(list.find((e) => e.id === "e4")?.status).toBe("Inactive");
  });
});

describe("payroll admin ops", () => {
  it("runs payroll for a fresh period and refuses a second run", async () => {
    const draft = await api.payroll.draft("2026-07");
    expect(draft.alreadyRun).toBe(false);
    const run = await api.payroll.run("2026-07");
    expect(run.status).toBe("Completed");
    expect(run.totalCost).toBe(draft.totalCost);
    await expect(api.payroll.run("2026-07")).rejects.toThrow();
  });
});

describe("leave + attendance + policies admin ops", () => {
  it("listAll returns every request with a resolved employee name", async () => {
    const all = await api.leave.listAll();
    expect(all.length).toBeGreaterThan(0);
    expect(all.every((x) => x.employeeName.length > 0)).toBe(true);
  });

  it("listForToday marks out-today employees as On-leave", async () => {
    const rows = await api.attendance.listForToday();
    expect(rows.find((r) => r.employeeId === "e5")?.status).toBe("On-leave");
    expect(rows.find((r) => r.employeeId === "e3")?.status).toBe("Present");
  });

  it("updating a leave policy persists the new entitlement", async () => {
    const updated = await api.policies.update("Annual", 20);
    expect(updated.entitlement).toBe(20);
    const list = await api.policies.list();
    expect(list.find((p) => p.type === "Annual")?.entitlement).toBe(20);
  });
});
