import { NavLink } from "react-router-dom";
import { HelpCircle, LogOut } from "lucide-react";
import { useAuth } from "@/lib/auth/AuthContext";
import { navForRole } from "@/lib/nav";
import { NAV_ICONS } from "@/lib/navIcons";
import { Avatar } from "@/components/Avatar";

export function Sidebar() {
  const { session, logout } = useAuth();
  if (!session) return null;
  return (
    <aside className="w-sidebar shrink-0 bg-surface border-r border-border flex flex-col h-screen fixed">
      <div className="h-topbar flex items-center px-6 font-semibold text-primary text-lg">HRMS</div>
      <nav className="flex-1 px-3 space-y-1">
        {navForRole(session.role).map((item) => {
          const Icon = NAV_ICONS[item.icon];
          return (
            <NavLink key={item.path} to={item.path}
              className={({ isActive }) => `flex items-center gap-3 px-3 py-2 rounded-control text-sm ${isActive ? "bg-primary text-white" : "text-text-secondary hover:bg-background"}`}>
              {Icon && <Icon size={18} />}
              {item.label}
            </NavLink>
          );
        })}
      </nav>
      <div className="border-t border-border p-3">
        <div className="mb-2 flex items-center gap-3 px-2 py-2">
          <Avatar name={session.name} size={36} />
          <div className="min-w-0 flex-1">
            <p className="truncate text-sm font-medium">{session.name}</p>
            <span className="inline-flex rounded-full bg-info-bg px-2 py-0.5 text-[11px] font-medium capitalize text-info">{session.role}</span>
          </div>
        </div>
        <NavLink to="/help"
          className={({ isActive }) => `flex items-center gap-3 rounded-control px-3 py-2 text-sm ${isActive ? "bg-primary text-white" : "text-text-secondary hover:bg-background"}`}>
          <HelpCircle size={18} /> Help Center
        </NavLink>
        <button onClick={logout}
          className="flex w-full items-center gap-3 rounded-control px-3 py-2 text-sm text-text-secondary hover:bg-background hover:text-danger">
          <LogOut size={18} /> Logout
        </button>
      </div>
    </aside>
  );
}
