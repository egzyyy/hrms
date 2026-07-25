import { NavLink } from "react-router-dom";
import { useAuth } from "@/lib/auth/AuthContext";
import { navForRole } from "@/lib/nav";

export function Sidebar() {
  const { session, logout } = useAuth();
  if (!session) return null;
  return (
    <aside className="w-sidebar shrink-0 bg-surface border-r border-border flex flex-col h-screen fixed">
      <div className="h-topbar flex items-center px-6 font-semibold text-primary text-lg">HRMS</div>
      <nav className="flex-1 px-3 space-y-1">
        {navForRole(session.role).map((item) => (
          <NavLink key={item.path} to={item.path}
            className={({ isActive }) => `flex items-center gap-3 px-3 py-2 rounded-control text-sm ${isActive ? "bg-primary text-white" : "text-text-secondary hover:bg-background"}`}>
            {item.label}
          </NavLink>
        ))}
      </nav>
      <div className="p-4 border-t border-border">
        <p className="text-sm font-medium">{session.email}</p>
        <button onClick={logout} className="text-xs text-text-secondary hover:text-danger mt-1">Log out</button>
      </div>
    </aside>
  );
}
