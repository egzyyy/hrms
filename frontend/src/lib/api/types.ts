import type { Employee, LeaveRequest, LeaveType, Holiday, ActivityItem, Role } from "@/lib/types";

export interface Session { email: string; role: Role; employeeId: string; }

export interface DeptCount { department: string; count: number; }
export interface OnboardingProgress { employeeId: string; name: string; title: string; done: number; total: number; pct: number; }
export interface PendingLeaveItem { request: LeaveRequest; employeeName: string; employeeDept: string; }

export interface AdminDashboardData {
  totalEmployees: number;
  pendingLeaveCount: number;
  presentTodayPct: number;
  lastPayrollCost: number;
  headcountByDept: DeptCount[];
  pendingLeave: PendingLeaveItem[];
  onboarding: OnboardingProgress[];
  recentActivity: ActivityItem[];
}

export interface AttendanceToday { employeeId: string; checkedInAt: string | null; checkedOutAt: string | null; }
export interface SelfLeaveBalance { type: LeaveType; entitlement: number; used: number; remaining: number; }

export interface SelfDashboardData {
  name: string;
  today: string;
  attendance: AttendanceToday;
  leaveBalances: SelfLeaveBalance[];
  onboarding: { done: number; total: number };
  recentLeave: LeaveRequest[];
  holidays: Holiday[];
}

export interface ApiClient {
  auth: { login(email: string): Promise<Session> };
  employees: { list(): Promise<Employee[]> };
  leave: {
    listForApprover(approverId: string): Promise<LeaveRequest[]>;
    approve(id: string): Promise<LeaveRequest>;
    reject(id: string): Promise<LeaveRequest>;
  };
  dashboard: {
    admin(): Promise<AdminDashboardData>;
    self(employeeId: string): Promise<SelfDashboardData>;
  };
  attendance: {
    today(employeeId: string): Promise<AttendanceToday>;
    checkIn(employeeId: string): Promise<AttendanceToday>;
    checkOut(employeeId: string): Promise<AttendanceToday>;
  };
}
