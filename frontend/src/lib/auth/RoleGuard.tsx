import { Navigate } from "react-router-dom";
import type { ReactNode } from "react";
import type { Role } from "@/lib/types";
import { useAuth } from "./AuthContext";

export function RoleGuard({ allow, children }: { allow: Role[]; children: ReactNode }) {
  const { session } = useAuth();
  if (!session) return <Navigate to="/login" replace />;
  if (!allow.includes(session.role)) return <Navigate to="/dashboard" replace />;
  return <>{children}</>;
}
