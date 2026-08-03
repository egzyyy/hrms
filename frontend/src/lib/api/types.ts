import type {
  Employee, LeaveRequest, LeaveType, Holiday, ActivityItem, Role,
  OnboardingTask, PayrollRun, LeavePolicy, Review, Notification,
} from "@/lib/types";

export interface Session { email: string; role: Role; employeeId: string; name: string; }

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

/** Fields an admin supplies to create or edit an employee. */
export interface EmployeeInput {
  name: string; email: string; phone: string; department: string; title: string;
  managerId: string | null; startDate: string; baseSalary: number; role: Role;
}

export interface LeaveWithEmployee { request: LeaveRequest; employeeName: string; employeeDept: string; }
export interface TeamLeaveItem {
  request: LeaveRequest; employeeName: string; employeeDept: string;
  remaining: number; entitlement: number; conflictCount: number;
}
export interface ReviewTarget { employee: Employee; lastReview: Review | null; }
export interface ReviewInput {
  employeeId: string; reviewerId: string; cycle: string;
  ratings: Record<string, number>; strengths: string; improvements: string; comments: string;
}
export interface LeaveRequestInput { employeeId: string; type: LeaveType; startDate: string; endDate: string; reason: string; }
export interface AttendanceDay { date: string; status: "Present" | "Absent" | "On-leave" | "Weekend"; hours: number; }

export type PerformanceRating = "Good" | "Average" | "Needs attention";
export interface PerformanceRecord {
  employeeId: string; name: string; department: string; title: string;
  attendanceScore: number; workScore: number; overallScore: number;
  rating: PerformanceRating; hasManagerReport: boolean; flagged: boolean; managerComment: string;
}
export interface PerformanceDetail extends PerformanceRecord { reviews: Review[]; recommendation: string; }
export interface AttendanceRow {
  employeeId: string; name: string; department: string;
  status: "Present" | "Absent" | "On-leave"; checkIn: string | null; checkOut: string | null; hours: number;
}
export interface PayrollRow { employeeId: string; name: string; base: number; allowances: number; deductions: number; net: number; }
export interface PayrollDraft { period: string; rows: PayrollRow[]; totalCost: number; alreadyRun: boolean; }
export interface MyPayslip { id: string; period: string; basePay: number; allowances: number; deductions: number; netPay: number; gross: number; }

export interface ApiClient {
  auth: { login(email: string, password?: string): Promise<Session> };
  employees: {
    list(): Promise<Employee[]>;
    get(id: string): Promise<Employee | undefined>;
    create(input: EmployeeInput): Promise<Employee>;
    update(id: string, input: Partial<EmployeeInput>): Promise<Employee>;
    deactivate(id: string): Promise<Employee>;
  };
  leave: {
    listForApprover(approverId: string): Promise<LeaveRequest[]>;
    teamRequests(approverId: string): Promise<TeamLeaveItem[]>;
    listAll(): Promise<LeaveWithEmployee[]>;
    myRequests(employeeId: string): Promise<LeaveRequest[]>;
    myBalances(employeeId: string): Promise<SelfLeaveBalance[]>;
    request(input: LeaveRequestInput): Promise<LeaveRequest>;
    cancel(id: string): Promise<void>;
    approve(id: string): Promise<LeaveRequest>;
    reject(id: string, note?: string): Promise<LeaveRequest>;
  };
  team: {
    members(managerId: string): Promise<Employee[]>;
  };
  reviews: {
    listForReviewer(reviewerId: string): Promise<ReviewTarget[]>;
    create(input: ReviewInput): Promise<Review>;
    forEmployee(employeeId: string): Promise<Review[]>;
    acknowledge(id: string): Promise<Review>;
  };
  dashboard: {
    admin(): Promise<AdminDashboardData>;
    self(employeeId: string): Promise<SelfDashboardData>;
  };
  attendance: {
    today(employeeId: string): Promise<AttendanceToday>;
    checkIn(employeeId: string): Promise<AttendanceToday>;
    checkOut(employeeId: string): Promise<AttendanceToday>;
    listForToday(): Promise<AttendanceRow[]>;
    listForTeam(managerId: string): Promise<AttendanceRow[]>;
    myMonth(employeeId: string): Promise<AttendanceDay[]>;
  };
  payroll: {
    draft(period: string): Promise<PayrollDraft>;
    history(): Promise<PayrollRun[]>;
    run(period: string): Promise<PayrollRun>;
    myPayslips(employeeId: string): Promise<MyPayslip[]>;
  };
  onboarding: {
    newHires(): Promise<OnboardingProgress[]>;
    tasksFor(employeeId: string): Promise<OnboardingTask[]>;
    toggleTask(taskId: string): Promise<OnboardingTask>;
  };
  policies: {
    list(): Promise<LeavePolicy[]>;
    update(type: LeaveType, entitlement: number): Promise<LeavePolicy>;
  };
  performance: {
    list(): Promise<PerformanceRecord[]>;
    get(employeeId: string): Promise<PerformanceDetail | undefined>;
  };
  notifications: {
    list(role: Role, employeeId: string): Promise<Notification[]>;
  };
  ai: {
    /** Ask the AI assistant a natural-language question about HR data. */
    ask(question: string): Promise<{ answer: string }>;
  };
}
