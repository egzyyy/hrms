import type {
  Employee, LeaveRequest, LeaveBalance, PayrollRun, Payslip,
  OnboardingTask, Review, Role, Holiday, ActivityItem, LeavePolicy,
} from "./types";

export interface SeedData {
  employees: Employee[]; leaveRequests: LeaveRequest[]; leaveBalances: LeaveBalance[];
  payrollRuns: PayrollRun[]; payslips: Payslip[]; onboardingTasks: OnboardingTask[];
  reviews: Review[]; holidays: Holiday[]; activity: ActivityItem[];
  leavePolicies: LeavePolicy[]; attendanceRates: Record<string, number>; outTodayIds: string[];
}

export const DEMO_ACCOUNTS: { email: string; role: Role; employeeId: string; password: string }[] = [
  { email: "admin@hrms.demo", role: "admin", employeeId: "e1", password: "admin123" },
  { email: "manager@hrms.demo", role: "manager", employeeId: "e2", password: "manager123" },
  { email: "employee@hrms.demo", role: "employee", employeeId: "e3", password: "employee123" },
];

// Standard 6-item onboarding checklist; `doneCount` items are marked complete.
const ONBOARDING_TEMPLATE = [
  ["Submit documents", "Upload ID and bank details"],
  ["Complete profile", "Fill personal info and emergency contact"],
  ["IT setup", "Collect laptop and set up accounts"],
  ["Security training", "Finish the security awareness module"],
  ["Meet the team", "Intro calls with the immediate team"],
  ["Benefits enrollment", "Choose health and retirement options"],
];

function onboardingFor(employeeId: string, doneCount: number): OnboardingTask[] {
  return ONBOARDING_TEMPLATE.map(([taskName, description], i) => ({
    id: `ob-${employeeId}-${i + 1}`,
    employeeId,
    taskName,
    description,
    dueDate: "2026-08-15",
    done: i < doneCount,
  }));
}

export function createSeed(): SeedData {
  // Six explicit employees include the three demo accounts.
  const employees: Employee[] = [
    { id: "e1", name: "Aisha Rahman", email: "admin@hrms.demo", phone: "011-1000", department: "HR", title: "HR Admin", managerId: null, startDate: "2022-01-10", status: "Active", baseSalary: 8000, role: "admin" },
    { id: "e2", name: "Ben Carter", email: "manager@hrms.demo", phone: "011-1001", department: "Engineering", title: "Engineering Manager", managerId: "e1", startDate: "2022-03-01", status: "Active", baseSalary: 9000, role: "manager" },
    { id: "e3", name: "Chloe Tan", email: "employee@hrms.demo", phone: "011-1002", department: "Engineering", title: "Software Engineer", managerId: "e2", startDate: "2024-06-15", status: "Active", baseSalary: 6000, role: "employee" },
    { id: "e4", name: "Daniel Lee", email: "daniel@hrms.demo", phone: "011-1003", department: "Engineering", title: "Software Engineer", managerId: "e2", startDate: "2023-09-01", status: "Active", baseSalary: 6200, role: "employee" },
    { id: "e5", name: "Elena Gomez", email: "elena@hrms.demo", phone: "011-1004", department: "Sales", title: "Sales Rep", managerId: "e1", startDate: "2023-02-20", status: "Active", baseSalary: 5500, role: "employee" },
    { id: "e6", name: "Farid Hassan", email: "farid@hrms.demo", phone: "011-1005", department: "Sales", title: "Sales Rep", managerId: "e1", startDate: "2025-05-05", status: "Active", baseSalary: 5500, role: "employee" },
  ];

  // Generate the rest so department headcounts hit the mockup's breakdown:
  // Engineering 18, Sales 12, Finance 10, HR 8 (48 total).
  const FIRST = ["Aaron", "Bella", "Caleb", "Dina", "Ethan", "Fiona", "Gabriel", "Hana", "Ian", "Jasmine", "Kevin", "Lena", "Marcus", "Nadia", "Omar", "Priya", "Quinn", "Rania", "Sam", "Tina", "Umar", "Vera", "Wei", "Xin", "Yusuf", "Zara", "Adam", "Bea", "Carl", "Dea", "Eli", "Faye", "Gio", "Huda", "Ivan", "Joy", "Kai", "Lia", "Milo", "Noor", "Otis", "Pia"];
  const LAST = ["Ng", "Lim", "Wong", "Ali", "Kaur", "Singh", "Rao", "Chen", "Kim", "Park", "Yap", "Ong", "Goh", "Rahim", "Aziz", "Das", "Roy", "Sim", "Teo", "Loh"];

  const plan: { department: string; add: number; manager: string; title: string; salary: number }[] = [
    { department: "Engineering", add: 15, manager: "e2", title: "Software Engineer", salary: 6300 },
    { department: "Sales", add: 10, manager: "e1", title: "Sales Rep", salary: 5600 },
    { department: "Finance", add: 10, manager: "e1", title: "Accountant", salary: 6100 },
    { department: "HR", add: 7, manager: "e1", title: "HR Generalist", salary: 5900 },
  ];

  let n = 7;
  let nameIdx = 0;
  for (const p of plan) {
    for (let i = 0; i < p.add; i++) {
      const first = FIRST[nameIdx % FIRST.length];
      const last = LAST[(nameIdx * 3) % LAST.length];
      nameIdx++;
      const id = `e${n}`;
      employees.push({
        id, name: `${first} ${last}`, email: `${first.toLowerCase()}.${last.toLowerCase()}@hrms.demo`,
        phone: `011-1${String(n).padStart(3, "0")}`, department: p.department, title: p.title,
        managerId: p.manager, startDate: "2023-01-15", status: "Active", baseSalary: p.salary, role: "employee",
      });
      n++;
    }
  }

  const leaveBalances: LeaveBalance[] = employees.flatMap((e) => [
    { employeeId: e.id, type: "Annual", entitlement: 16, used: 4 },
    { employeeId: e.id, type: "Sick", entitlement: 10, used: 2 },
    { employeeId: e.id, type: "Unpaid", entitlement: 0, used: 0 },
  ]);

  const leaveRequests: LeaveRequest[] = [
    { id: "lr1", employeeId: "e3", type: "Annual", startDate: "2026-08-03", endDate: "2026-08-05", days: 3, reason: "Family trip", status: "Pending", approverId: "e2", appliedOn: "2026-07-20" },
    { id: "lr2", employeeId: "e4", type: "Sick", startDate: "2026-07-10", endDate: "2026-07-10", days: 1, reason: "Flu", status: "Approved", approverId: "e2", appliedOn: "2026-07-09" },
    { id: "lr3", employeeId: "e5", type: "Annual", startDate: "2026-07-28", endDate: "2026-07-30", days: 3, reason: "Personal", status: "Pending", approverId: "e1", appliedOn: "2026-07-22" },
    { id: "lr4", employeeId: "e8", type: "Annual", startDate: "2026-08-01", endDate: "2026-08-01", days: 1, reason: "Errand", status: "Pending", approverId: "e1", appliedOn: "2026-07-23" },
    { id: "lr5", employeeId: "e20", type: "Sick", startDate: "2026-08-04", endDate: "2026-08-06", days: 3, reason: "Medical", status: "Pending", approverId: "e1", appliedOn: "2026-07-24" },
    { id: "lr6", employeeId: "e3", type: "Sick", startDate: "2026-06-02", endDate: "2026-06-03", days: 2, reason: "Cold", status: "Approved", approverId: "e2", appliedOn: "2026-06-01" },
    { id: "lr7", employeeId: "e3", type: "Annual", startDate: "2026-05-20", endDate: "2026-05-25", days: 6, reason: "Vacation", status: "Approved", approverId: "e2", appliedOn: "2026-05-10" },
  ];

  const activeCount = employees.filter((e) => e.status === "Active").length;
  const payrollRuns: PayrollRun[] = [
    { id: "pr1", period: "2026-06", runDate: "2026-06-28", headcount: activeCount, totalCost: 0, status: "Completed" },
  ];
  const payslips: Payslip[] = employees.map((e, i) => ({
    id: `ps${i + 1}`, runId: "pr1", employeeId: e.id,
    basePay: e.baseSalary, allowances: 500, deductions: Math.round(e.baseSalary * 0.11),
    netPay: e.baseSalary + 500 - Math.round(e.baseSalary * 0.11),
  }));
  payrollRuns[0].totalCost = payslips.reduce((sum, p) => sum + p.basePay + p.allowances, 0);

  // Onboarding checklists: the demo employee plus a few recent hires (for the admin widget).
  const onboardingTasks: OnboardingTask[] = [
    ...onboardingFor("e2", 4),
    ...onboardingFor("e3", 4),
    ...onboardingFor("e6", 5),
    ...onboardingFor("e10", 2),
    ...onboardingFor("e25", 1),
  ];

  const reviews: Review[] = [
    { id: "rv1", employeeId: "e3", reviewerId: "e2", cycle: "2026-H1", ratings: { Quality: 4, Communication: 4, Ownership: 5 }, strengths: "Reliable and thorough.", improvements: "Speak up more in planning.", comments: "Strong half.", status: "Submitted" },
    { id: "rv2", employeeId: "e4", reviewerId: "e2", cycle: "2026-H1", ratings: { Quality: 2, Communication: 2, Ownership: 3 }, strengths: "Handles core tasks when present.", improvements: "Missed deadlines; needs to raise code quality and communicate blockers early.", comments: "Performance below expectations this cycle — needs close support.", status: "Submitted" },
    { id: "rv3", employeeId: "e10", reviewerId: "e2", cycle: "2026-H1", ratings: { Quality: 3, Communication: 2, Ownership: 3 }, strengths: "Willing to learn.", improvements: "Attendance and responsiveness need to improve.", comments: "Still ramping up; watch attendance.", status: "Submitted" },
  ];

  // Attendance reliability per employee (0-100). Unlisted employees default to a strong rate.
  const attendanceRates: Record<string, number> = { e4: 66, e10: 74, e5: 83, e20: 88, e3: 97 };

  const holidays: Holiday[] = [
    { date: "2026-08-31", label: "National Day", weekday: "Monday" },
    { date: "2026-09-16", label: "Malaysia Day", weekday: "Wednesday" },
    { date: "2026-11-08", label: "Deepavali", weekday: "Sunday" },
    { date: "2026-12-25", label: "Christmas Day", weekday: "Friday" },
  ];

  const activity: ActivityItem[] = [
    { id: "ac1", text: "Chloe Tan's leave request was approved.", when: "10 mins ago" },
    { id: "ac2", text: "New employee Farid Hassan onboarded.", when: "2 hours ago" },
    { id: "ac3", text: "June payroll finalized.", when: "Yesterday, 4:30 PM" },
    { id: "ac4", text: "Elena Gomez submitted a leave request.", when: "Yesterday, 11:02 AM" },
  ];

  const leavePolicies: LeavePolicy[] = [
    { type: "Annual", entitlement: 16 },
    { type: "Sick", entitlement: 10 },
    { type: "Unpaid", entitlement: 0 },
  ];

  // ~9% of the roster is out today (leave/absent) → drives the "Present Today" KPI.
  const outTodayIds = ["e5", "e8", "e20", "e33"];

  return {
    employees, leaveRequests, leaveBalances, payrollRuns, payslips, onboardingTasks,
    reviews, holidays, activity, leavePolicies, attendanceRates, outTodayIds,
  };
}
