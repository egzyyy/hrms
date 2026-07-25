import { Routes, Route, Navigate } from "react-router-dom";
import { AppLayout } from "./AppLayout";
import { LoginPage } from "./LoginPage";
import { PageHeader } from "@/components/PageHeader";
import { RoleGuard } from "@/lib/auth/RoleGuard";

function DashboardPlaceholder() {
  return <PageHeader title="Dashboard" breadcrumb="Home" />;
}

export function AppRoutes() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route element={<AppLayout />}>
        <Route
          path="/dashboard"
          element={
            <RoleGuard allow={["admin", "manager", "employee"]}>
              <DashboardPlaceholder />
            </RoleGuard>
          }
        />
      </Route>
      <Route path="*" element={<Navigate to="/dashboard" replace />} />
    </Routes>
  );
}
