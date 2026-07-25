import { Outlet, Navigate } from "react-router-dom";
import { useAuth } from "@/lib/auth/AuthContext";
import { Sidebar } from "./Sidebar";
import { Topbar } from "./Topbar";

export function AppLayout() {
  const { session } = useAuth();
  if (!session) return <Navigate to="/login" replace />;
  return (
    <div className="min-h-screen">
      <Sidebar />
      <div className="ml-sidebar">
        <Topbar />
        <main className="p-8 max-w-[1200px] mx-auto"><Outlet /></main>
      </div>
    </div>
  );
}
