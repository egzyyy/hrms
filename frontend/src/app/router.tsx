import type { ReactNode } from "react";
import { Routes, Route, Navigate } from "react-router-dom";
import { AppLayout } from "./AppLayout";
import { LoginPage } from "./LoginPage";
import { RoleGuard } from "@/lib/auth/RoleGuard";
import { useAuth } from "@/lib/auth/AuthContext";
import { Dashboard } from "@/features/dashboard/Dashboard";
import { EmployeesPage } from "@/features/employees/EmployeesPage";
import { LeaveManagementPage } from "@/features/leave/LeaveManagementPage";
import { AttendancePage } from "@/features/attendance/AttendancePage";
import { PayrollPage } from "@/features/payroll/PayrollPage";
import { OnboardingPage } from "@/features/onboarding/OnboardingPage";
import { SettingsPage } from "@/features/settings/SettingsPage";
import { ComingSoon } from "@/features/ComingSoon";

/** On routes shared across roles, admins get the real page and other roles see a placeholder for now. */
function AdminOr({ page, title }: { page: ReactNode; title: string }) {
  const { session } = useAuth();
  return session?.role === "admin" ? <>{page}</> : <ComingSoon title={title} />;
}

export function AppRoutes() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route element={<AppLayout />}>
        <Route path="/dashboard" element={<RoleGuard allow={["admin", "manager", "employee"]}><Dashboard /></RoleGuard>} />
        <Route path="/employees" element={<RoleGuard allow={["admin"]}><EmployeesPage /></RoleGuard>} />
        <Route path="/payroll" element={<RoleGuard allow={["admin"]}><PayrollPage /></RoleGuard>} />
        <Route path="/settings" element={<RoleGuard allow={["admin"]}><SettingsPage /></RoleGuard>} />
        <Route path="/leave" element={<RoleGuard allow={["admin", "manager", "employee"]}><AdminOr page={<LeaveManagementPage />} title="Leave" /></RoleGuard>} />
        <Route path="/attendance" element={<RoleGuard allow={["admin", "manager", "employee"]}><AdminOr page={<AttendancePage />} title="Attendance" /></RoleGuard>} />
        <Route path="/onboarding" element={<RoleGuard allow={["admin", "employee"]}><AdminOr page={<OnboardingPage />} title="Onboarding" /></RoleGuard>} />
        <Route path="/reviews" element={<RoleGuard allow={["admin", "manager", "employee"]}><ComingSoon title="Reviews" /></RoleGuard>} />
        <Route path="/profile" element={<RoleGuard allow={["employee"]}><ComingSoon title="My Profile" /></RoleGuard>} />
        <Route path="/payslips" element={<RoleGuard allow={["employee"]}><ComingSoon title="My Payslips" /></RoleGuard>} />
      </Route>
      <Route path="*" element={<Navigate to="/dashboard" replace />} />
    </Routes>
  );
}
