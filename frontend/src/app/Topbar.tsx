import { useQuery } from "@tanstack/react-query";
import { useNavigate } from "react-router-dom";
import { Bell, Mail, HelpCircle, LogOut, User } from "lucide-react";
import { api } from "@/lib/api";
import { useAuth } from "@/lib/auth/AuthContext";
import type { Role } from "@/lib/types";
import { Avatar } from "@/components/Avatar";
import { HeaderMenu } from "@/components/HeaderMenu";

export function Topbar() {
  const { session, setRole, logout } = useAuth();
  const navigate = useNavigate();

  const { data: notifications } = useQuery({
    queryKey: ["notifications", session?.role, session?.employeeId],
    queryFn: () => api.notifications.list(session!.role, session!.employeeId),
    enabled: !!session,
  });
  const { data: messages } = useQuery({
    queryKey: ["messages", session?.employeeId],
    queryFn: () => api.messages.list(session!.employeeId),
    enabled: !!session,
  });

  const unreadN = notifications?.filter((n) => n.unread).length ?? 0;
  const unreadM = messages?.filter((m) => m.unread).length ?? 0;

  return (
    <header className="flex h-topbar items-center justify-end gap-2 border-b border-border bg-surface px-6">
      <label className="text-xs text-text-secondary">Demo role:</label>
      <select
        className="mr-2 h-9 rounded-control border border-border px-2 text-sm"
        value={session?.role} onChange={(e) => void setRole(e.target.value as Role)}
      >
        <option value="admin">Admin</option>
        <option value="manager">Manager</option>
        <option value="employee">Employee</option>
      </select>

      {/* Notifications */}
      <HeaderMenu trigger={<Bell size={20} />} badge={unreadN}>
        {() => (
          <div>
            <div className="border-b border-border px-4 py-3 text-sm font-semibold">Notifications</div>
            {(notifications ?? []).length === 0 ? (
              <p className="px-4 py-6 text-center text-sm text-text-secondary">You're all caught up.</p>
            ) : (
              <ul className="max-h-80 overflow-y-auto">
                {notifications!.map((n) => (
                  <li key={n.id} className="flex gap-3 border-b border-border px-4 py-3 last:border-0">
                    <span className={`mt-1.5 h-2 w-2 shrink-0 rounded-full ${n.unread ? "bg-primary" : "bg-transparent"}`} />
                    <div>
                      <p className="text-sm">{n.text}</p>
                      <p className="text-xs text-text-secondary">{n.when}</p>
                    </div>
                  </li>
                ))}
              </ul>
            )}
          </div>
        )}
      </HeaderMenu>

      {/* Messages */}
      <HeaderMenu trigger={<Mail size={20} />} badge={unreadM}>
        {() => (
          <div>
            <div className="border-b border-border px-4 py-3 text-sm font-semibold">Messages</div>
            <ul className="max-h-80 overflow-y-auto">
              {(messages ?? []).map((m) => (
                <li key={m.id} className="border-b border-border px-4 py-3 last:border-0">
                  <div className="flex items-center justify-between">
                    <span className={`text-sm ${m.unread ? "font-semibold" : "font-medium"}`}>{m.from}</span>
                    <span className="text-xs text-text-secondary">{m.when}</span>
                  </div>
                  <p className="text-sm">{m.subject}</p>
                  <p className="truncate text-xs text-text-secondary">{m.preview}</p>
                </li>
              ))}
            </ul>
          </div>
        )}
      </HeaderMenu>

      {/* Profile */}
      <HeaderMenu width="w-64" trigger={session ? <Avatar name={session.name} size={32} /> : <User size={20} />}>
        {(close) => (
          <div>
            <div className="border-b border-border px-4 py-3">
              <p className="text-sm font-semibold">{session?.name}</p>
              <p className="text-xs text-text-secondary">{session?.email}</p>
              <span className="mt-1 inline-flex rounded-full bg-info-bg px-2 py-0.5 text-[11px] font-medium capitalize text-info">{session?.role}</span>
            </div>
            <div className="py-1">
              {session?.role === "employee" && (
                <MenuItem icon={<User size={16} />} label="My Profile" onClick={() => { close(); navigate("/profile"); }} />
              )}
              <MenuItem icon={<HelpCircle size={16} />} label="Help Center" onClick={() => { close(); navigate("/help"); }} />
              <MenuItem icon={<LogOut size={16} />} label="Logout" danger onClick={() => { close(); logout(); }} />
            </div>
          </div>
        )}
      </HeaderMenu>
    </header>
  );
}

function MenuItem({ icon, label, onClick, danger }: { icon: React.ReactNode; label: string; onClick: () => void; danger?: boolean }) {
  return (
    <button
      onClick={onClick}
      className={`flex w-full items-center gap-3 px-4 py-2 text-sm hover:bg-background ${danger ? "text-danger" : "text-text-primary"}`}
    >
      {icon} {label}
    </button>
  );
}
