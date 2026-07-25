import { useAuth } from "@/lib/auth/AuthContext";
import type { Role } from "@/lib/types";

export function Topbar() {
  const { session, setRole } = useAuth();
  return (
    <header className="h-topbar border-b border-border bg-surface flex items-center justify-end px-6 gap-3">
      <label className="text-xs text-text-secondary">Demo role:</label>
      <select className="border border-border rounded-control text-sm px-2 py-1"
        value={session?.role} onChange={(e) => void setRole(e.target.value as Role)}>
        <option value="admin">Admin</option>
        <option value="manager">Manager</option>
        <option value="employee">Employee</option>
      </select>
    </header>
  );
}
