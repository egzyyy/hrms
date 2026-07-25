import type {
  Employee, LeaveRequest, LeaveBalance, PayrollRun, Payslip,
  OnboardingTask, Review, Role,
} from "./types";

export interface SeedData {
  employees: Employee[]; leaveRequests: LeaveRequest[]; leaveBalances: LeaveBalance[];
  payrollRuns: PayrollRun[]; payslips: Payslip[]; onboardingTasks: OnboardingTask[]; reviews: Review[];
}

export const DEMO_ACCOUNTS: { email: string; role: Role; employeeId: string }[] = [
  { email: "admin@hrms.demo", role: "admin", employeeId: "e1" },
  { email: "manager@hrms.demo", role: "manager", employeeId: "e2" },
  { email: "employee@hrms.demo", role: "employee", employeeId: "e3" },
];

export function createSeed(): SeedData {
  const employees: Employee[] = [
    { id: "e1", name: "Aisha Rahman", email: "admin@hrms.demo", phone: "011-1000", department: "HR", title: "HR Admin", managerId: null, startDate: "2022-01-10", status: "Active", baseSalary: 8000, role: "admin" },
    { id: "e2", name: "Ben Carter", email: "manager@hrms.demo", phone: "011-1001", department: "Engineering", title: "Engineering Manager", managerId: "e1", startDate: "2022-03-01", status: "Active", baseSalary: 9000, role: "manager" },
    { id: "e3", name: "Chloe Tan", email: "employee@hrms.demo", phone: "011-1002", department: "Engineering", title: "Software Engineer", managerId: "e2", startDate: "2024-06-15", status: "Active", baseSalary: 6000, role: "employee" },
    { id: "e4", name: "Daniel Lee", email: "daniel@hrms.demo", phone: "011-1003", department: "Engineering", title: "Software Engineer", managerId: "e2", startDate: "2023-09-01", status: "Active", baseSalary: 6200, role: "employee" },
    { id: "e5", name: "Elena Gomez", email: "elena@hrms.demo", phone: "011-1004", department: "Sales", title: "Sales Rep", managerId: "e1", startDate: "2023-02-20", status: "Active", baseSalary: 5500, role: "employee" },
    { id: "e6", name: "Farid Hassan", email: "farid@hrms.demo", phone: "011-1005", department: "Sales", title: "Sales Rep", managerId: "e1", startDate: "2025-05-05", status: "Active", baseSalary: 5500, role: "employee" },
  ];

  const leaveBalances: LeaveBalance[] = employees.flatMap((e) => [
    { employeeId: e.id, type: "Annual", entitlement: 16, used: 4 },
    { employeeId: e.id, type: "Sick", entitlement: 10, used: 1 },
    { employeeId: e.id, type: "Unpaid", entitlement: 0, used: 0 },
  ]);

  const leaveRequests: LeaveRequest[] = [
    { id: "lr1", employeeId: "e3", type: "Annual", startDate: "2026-08-03", endDate: "2026-08-05", days: 3, reason: "Family trip", status: "Pending", approverId: "e2", appliedOn: "2026-07-20" },
    { id: "lr2", employeeId: "e4", type: "Sick", startDate: "2026-07-10", endDate: "2026-07-10", days: 1, reason: "Flu", status: "Approved", approverId: "e2", appliedOn: "2026-07-09" },
    { id: "lr3", employeeId: "e5", type: "Annual", startDate: "2026-07-28", endDate: "2026-07-30", days: 3, reason: "Personal", status: "Pending", approverId: "e1", appliedOn: "2026-07-22" },
  ];

  const payrollRuns: PayrollRun[] = [
    { id: "pr1", period: "2026-06", runDate: "2026-06-28", headcount: 6, totalCost: 40200, status: "Completed" },
  ];
  const payslips: Payslip[] = employees.map((e, i) => ({
    id: `ps${i + 1}`, runId: "pr1", employeeId: e.id,
    basePay: e.baseSalary, allowances: 500, deductions: Math.round(e.baseSalary * 0.11),
    netPay: e.baseSalary + 500 - Math.round(e.baseSalary * 0.11),
  }));

  const onboardingTasks: OnboardingTask[] = [
    { id: "ob1", employeeId: "e6", taskName: "Submit documents", description: "Upload ID and bank details", dueDate: "2026-05-10", done: true },
    { id: "ob2", employeeId: "e6", taskName: "Complete profile", description: "Fill personal info", dueDate: "2026-05-10", done: true },
    { id: "ob3", employeeId: "e6", taskName: "Security training", description: "Finish the security module", dueDate: "2026-05-15", done: false },
    { id: "ob4", employeeId: "e6", taskName: "Meet the team", description: "Intro calls with the Sales team", dueDate: "2026-05-15", done: false },
  ];

  const reviews: Review[] = [
    { id: "rv1", employeeId: "e3", reviewerId: "e2", cycle: "2026-H1", ratings: { Quality: 4, Communication: 4, Ownership: 5 }, strengths: "Reliable and thorough.", improvements: "Speak up more in planning.", comments: "Strong half.", status: "Submitted" },
  ];

  return { employees, leaveRequests, leaveBalances, payrollRuns, payslips, onboardingTasks, reviews };
}
