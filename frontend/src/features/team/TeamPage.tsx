import { useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Search } from "lucide-react";
import { api } from "@/lib/api";
import { useAuth } from "@/lib/auth/AuthContext";
import { PageHeader } from "@/components/PageHeader";
import { Card } from "@/components/Card";
import { Avatar } from "@/components/Avatar";
import { StatusChip } from "@/components/StatusChip";
import { SkeletonLoader } from "@/components/SkeletonLoader";

/** Manager's team: all direct reports under the current manager. */
export function TeamPage() {
  const { session } = useAuth();
  const managerId = session!.employeeId;
  const { data: members, isLoading } = useQuery({ queryKey: ["team", managerId], queryFn: () => api.team.members(managerId) });
  const [search, setSearch] = useState("");

  const rows = useMemo(() => {
    const q = search.trim().toLowerCase();
    return (members ?? []).filter((e) => !q || e.name.toLowerCase().includes(q) || e.title.toLowerCase().includes(q));
  }, [members, search]);

  return (
    <>
      <PageHeader title="Team" breadcrumb="Home / Team" />
      <Card title={members ? `${members.length} team member${members.length === 1 ? "" : "s"}` : "Team"}>
        <div className="mb-4">
          <div className="relative max-w-xs">
            <Search size={16} className="absolute left-3 top-1/2 -translate-y-1/2 text-text-secondary" />
            <input value={search} onChange={(e) => setSearch(e.target.value)} placeholder="Search team"
              className="h-10 w-full rounded-control border border-border pl-9 pr-3 text-sm" />
          </div>
        </div>
        {isLoading ? (
          <SkeletonLoader rows={6} />
        ) : (members ?? []).length === 0 ? (
          <p className="py-10 text-center text-sm text-text-secondary">You have no direct reports.</p>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead className="bg-background">
                <tr>
                  {["Name", "Job Title", "Department", "Email", "Status"].map((h) => (
                    <th key={h} className="px-4 py-3 text-left text-xs font-semibold text-text-secondary">{h}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {rows.map((e) => (
                  <tr key={e.id} className="border-t border-border hover:bg-background">
                    <td className="px-4 py-3">
                      <div className="flex items-center gap-3"><Avatar name={e.name} size={32} /><span className="font-medium">{e.name}</span></div>
                    </td>
                    <td className="px-4 py-3">{e.title}</td>
                    <td className="px-4 py-3">{e.department}</td>
                    <td className="px-4 py-3 text-text-secondary">{e.email}</td>
                    <td className="px-4 py-3"><StatusChip status={e.status} /></td>
                  </tr>
                ))}
                {rows.length === 0 && (
                  <tr><td colSpan={5} className="px-4 py-10 text-center text-sm text-text-secondary">No matches.</td></tr>
                )}
              </tbody>
            </table>
          </div>
        )}
      </Card>
    </>
  );
}
