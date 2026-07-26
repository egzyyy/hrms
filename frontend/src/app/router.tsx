import type { ReactNode } from "react";
import { Routes, Route, Navigate } from "react-router-dom";
import { AppLayout } from "./AppLayout";
import { LoginPage } from "./LoginPage";
import { RoleGuard } from "@/lib/auth/RoleGuard";
import { useAuth } from "@/lib/auth/AuthContext";
import { Dashboard } from "@/features/dashboard/Dashboard";
import { EmployeesPage } from "@/features/employees/EmployeesPage";
import { TeamPage } from "@/features/team/TeamPage";
import { LeaveManagementPage } from "@/features/leave/LeaveManagementPage";
import { TimeOffPage } from "@/features/timeoff/TimeOffPage";
import { EmployeeTimeOffPage } from "@/features/timeoff/EmployeeTimeOffPage";
import { AttendancePage } from "@/features/attendance/AttendancePage";
import { PayrollPage } from "@/features/payroll/PayrollPage";
import { MyPayslipsPage } from "@/features/payroll/MyPayslipsPage";
import { OnboardingPage } from "@/features/onboarding/OnboardingPage";
import { SettingsPage } from "@/features/settings/SettingsPage";
import { ProfileSettingsPage } from "@/features/settings/ProfileSettingsPage";
import { TeamReviewsPage } from "@/features/reviews/TeamReviewsPage";
import { EmployeeReviewsPage } from "@/features/reviews/EmployeeReviewsPage";
import { AdminPerformancePage } from "@/features/performance/AdminPerformancePage";
import { ComingSoon } from "@/features/ComingSoon";

/** Renders the element for the current role on a shared route; falls back to a placeholder. */
function RoleView({ admin, manager, employee, title }: { admin?: ReactNode; manager?: ReactNode; employee?: ReactNode; title: string }) {
  const { session } = useAuth();
  const el = session?.role === "admin" ? admin : session?.role === "manager" ? manager : employee;
  return <>{el ?? <ComingSoon title={title} />}</>;
}

export function AppRoutes() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route element={<AppLayout />}>
        <Route path="/dashboard" element={<RoleGuard allow={["admin", "manager", "employee"]}><Dashboard /></RoleGuard>} />
        <Route path="/employees" element={<RoleGuard allow={["admin"]}><EmployeesPage /></RoleGuard>} />
        <Route path="/team" element={<RoleGuard allow={["admin", "manager", "employee"]}><TeamPage /></RoleGuard>} />
        <Route path="/payroll" element={<RoleGuard allow={["admin", "manager", "employee"]}><RoleView admin={<PayrollPage />} manager={<MyPayslipsPage />} employee={<MyPayslipsPage />} title="Payroll" /></RoleGuard>} />
        <Route path="/settings" element={<RoleGuard allow={["admin", "manager", "employee"]}><RoleView admin={<SettingsPage />} manager={<ProfileSettingsPage />} employee={<ProfileSettingsPage />} title="Settings" /></RoleGuard>} />
        <Route path="/leave" element={<RoleGuard allow={["admin", "manager", "employee"]}><RoleView admin={<LeaveManagementPage />} manager={<TimeOffPage />} employee={<EmployeeTimeOffPage />} title="Leave" /></RoleGuard>} />
        <Route path="/attendance" element={<RoleGuard allow={["admin", "manager", "employee"]}><RoleView admin={<AttendancePage />} title="Attendance" /></RoleGuard>} />
        <Route path="/reviews" element={<RoleGuard allow={["admin", "manager", "employee"]}><RoleView manager={<TeamReviewsPage />} employee={<EmployeeReviewsPage />} title="Reviews" /></RoleGuard>} />
        <Route path="/onboarding" element={<RoleGuard allow={["admin", "employee"]}><RoleView admin={<OnboardingPage />} title="Onboarding" /></RoleGuard>} />
        <Route path="/performance" element={<RoleGuard allow={["admin"]}><AdminPerformancePage /></RoleGuard>} />
        <Route path="/help" element={<RoleGuard allow={["admin", "manager", "employee"]}><ComingSoon title="Help Center" /></RoleGuard>} />
      </Route>
      <Route path="*" element={<Navigate to="/dashboard" replace />} />
    </Routes>
  );
}
