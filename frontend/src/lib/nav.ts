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
    { label: "Performance", path: "/performance", icon: "trending-up" },
    { label: "Settings", path: "/settings", icon: "settings" },
  ],
  manager: [
    { label: "Dashboard", path: "/dashboard", icon: "layout-dashboard" },
    { label: "Team", path: "/team", icon: "users" },
    { label: "Payroll", path: "/payroll", icon: "wallet" },
    { label: "Time Off", path: "/leave", icon: "calendar" },
    { label: "Performance", path: "/reviews", icon: "star" },
    { label: "Settings", path: "/settings", icon: "settings" },
  ],
  employee: [
    { label: "Dashboard", path: "/dashboard", icon: "layout-dashboard" },
    { label: "Payroll", path: "/payroll", icon: "wallet" },
    { label: "Time Off", path: "/leave", icon: "calendar" },
    { label: "Performance", path: "/reviews", icon: "star" },
    { label: "Settings", path: "/settings", icon: "settings" },
  ],
};

export const navForRole = (role: Role): NavItem[] => NAV[role];
