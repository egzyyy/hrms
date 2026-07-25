import type { Employee, LeaveRequest, Role } from "@/lib/types";

export interface Session { email: string; role: Role; employeeId: string; }

export interface ApiClient {
  auth: { login(email: string): Promise<Session> };
  employees: { list(): Promise<Employee[]> };
  leave: {
    listForApprover(approverId: string): Promise<LeaveRequest[]>;
    approve(id: string): Promise<LeaveRequest>;
  };
}
