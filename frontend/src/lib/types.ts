export type Role = "admin" | "manager" | "employee";

export type Status =
  | "Pending" | "Approved" | "Rejected" | "Completed"
  | "Active" | "Inactive" | "Acknowledged" | "Submitted"
  | "Present" | "Absent" | "On-leave";

export type StatusVariant = "success" | "warning" | "danger" | "info" | "neutral";

export function statusVariant(status: Status): StatusVariant {
  switch (status) {
    case "Approved": case "Completed": case "Active": case "Present":
    case "Acknowledged": return "success";
    case "Pending": case "Submitted": return "warning";
    case "Rejected": case "Absent": return "danger";
    case "On-leave": return "info";
    default: return "neutral";
  }
}

export type LeaveType = "Annual" | "Sick" | "Unpaid";

export interface Employee {
  id: string; name: string; email: string; phone: string;
  department: string; title: string; managerId: string | null;
  startDate: string; status: Extract<Status, "Active" | "Inactive">;
  baseSalary: number; role: Role;
}
export interface LeaveRequest {
  id: string; employeeId: string; type: LeaveType;
  startDate: string; endDate: string; days: number; reason: string;
  status: Extract<Status, "Pending" | "Approved" | "Rejected">;
  approverId: string | null; appliedOn: string; note?: string;
}
export interface LeaveBalance { employeeId: string; type: LeaveType; entitlement: number; used: number; }
export interface Payslip { id: string; runId: string; employeeId: string; basePay: number; allowances: number; deductions: number; netPay: number; }
export interface PayrollRun { id: string; period: string; runDate: string; headcount: number; totalCost: number; status: Extract<Status, "Completed">; }
export interface OnboardingTask { id: string; employeeId: string; taskName: string; description: string; dueDate: string; done: boolean; }
export interface Review {
  id: string; employeeId: string; reviewerId: string; cycle: string;
  ratings: Record<string, number>; strengths: string; improvements: string; comments: string;
  status: Extract<Status, "Submitted" | "Acknowledged">;
}
export interface Holiday { date: string; label: string; weekday: string; }
export interface ActivityItem { id: string; text: string; when: string; }
export interface LeavePolicy { type: LeaveType; entitlement: number; }
export interface Notification { id: string; text: string; when: string; unread: boolean; }
export interface Message { id: string; from: string; subject: string; preview: string; when: string; unread: boolean; }
