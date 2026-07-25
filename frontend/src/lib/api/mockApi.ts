import { createSeed, DEMO_ACCOUNTS } from "@/lib/seed";
import type { ApiClient } from "./types";

const delay = <T>(value: T, ms = 200): Promise<T> =>
  new Promise((resolve) => setTimeout(() => resolve(value), ms));

export function createMockApi(): ApiClient {
  const db = createSeed();
  return {
    auth: {
      async login(email) {
        const acct = DEMO_ACCOUNTS.find((a) => a.email === email);
        if (!acct) throw new Error("Invalid credentials");
        return delay({ email: acct.email, role: acct.role, employeeId: acct.employeeId });
      },
    },
    employees: {
      list: () => delay(db.employees.map((e) => ({ ...e }))),
    },
    leave: {
      listForApprover: (approverId) =>
        delay(db.leaveRequests.filter((r) => r.approverId === approverId).map((r) => ({ ...r }))),
      approve: async (id) => {
        const req = db.leaveRequests.find((r) => r.id === id);
        if (!req) throw new Error("Not found");
        req.status = "Approved";
        return delay({ ...req });
      },
    },
  };
}
