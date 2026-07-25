import { useAuth } from "@/lib/auth/AuthContext";
import { AdminDashboard } from "./AdminDashboard";
import { SelfDashboard } from "./SelfDashboard";

/** Admins get the company-wide dashboard; managers and employees get the self-service view. */
export function Dashboard() {
  const { session } = useAuth();
  if (session?.role === "admin") return <AdminDashboard />;
  return <SelfDashboard />;
}
