import type { Role } from "./types";

export interface NavItem { label: string; path: string; icon: string; }

const NAV: Record<Role, NavItem[]> = {
  admin: [
    { label: "Dashboard", path: "/dashboard", icon: "layout-dashboard" },
    { label: "Employees", path: "/employees", icon: "users" },
    { label: "Leave", path: "/leave", icon: "calendar" },
    { label: "Attendance", path: "/attendance", icon: "clock" },
    { label: "Payroll", path: "/payroll", icon: "wallet" },
    { label: "Onboarding", path: "/onboarding", icon: "clipboard-check" },
    { label: "Settings", path: "/settings", icon: "settings" },
  ],
  manager: [
    { label: "Dashboard", path: "/dashboard", icon: "layout-dashboard" },
    { label: "Directory", path: "/directory", icon: "users" },
    { label: "Payroll", path: "/payroll", icon: "wallet" },
    { label: "Time Off", path: "/leave", icon: "calendar" },
    { label: "Performance", path: "/reviews", icon: "star" },
    { label: "Settings", path: "/settings", icon: "settings" },
  ],
  employee: [
    { label: "Dashboard", path: "/dashboard", icon: "layout-dashboard" },
    { label: "My Profile", path: "/profile", icon: "user" },
    { label: "My Leave", path: "/leave", icon: "calendar" },
    { label: "My Attendance", path: "/attendance", icon: "clock" },
    { label: "My Payslips", path: "/payslips", icon: "wallet" },
    { label: "My Onboarding", path: "/onboarding", icon: "clipboard-check" },
    { label: "My Reviews", path: "/reviews", icon: "star" },
  ],
};

export const navForRole = (role: Role): NavItem[] => NAV[role];
