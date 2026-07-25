import { Routes, Route, Navigate } from "react-router-dom";
import { AppLayout } from "./AppLayout";
import { LoginPage } from "./LoginPage";
import { RoleGuard } from "@/lib/auth/RoleGuard";
import { Dashboard } from "@/features/dashboard/Dashboard";

export function AppRoutes() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route element={<AppLayout />}>
        <Route
          path="/dashboard"
          element={
            <RoleGuard allow={["admin", "manager", "employee"]}>
              <Dashboard />
            </RoleGuard>
          }
        />
      </Route>
      <Route path="*" element={<Navigate to="/dashboard" replace />} />
    </Routes>
  );
}
