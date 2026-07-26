import { useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Search } from "lucide-react";
import { api } from "@/lib/api";
import { PageHeader } from "@/components/PageHeader";
import { Card } from "@/components/Card";
import { Avatar } from "@/components/Avatar";
import { StatusChip } from "@/components/StatusChip";
import { SkeletonLoader } from "@/components/SkeletonLoader";

export function DirectoryPage() {
  const { data: employees, isLoading } = useQuery({ queryKey: ["employees"], queryFn: () => api.employees.list() });
  const [search, setSearch] = useState("");
  const [dept, setDept] = useState("All");

  const nameById = useMemo(() => new Map((employees ?? []).map((e) => [e.id, e.name])), [employees]);
  const departments = useMemo(() => ["All", ...new Set((employees ?? []).map((e) => e.department))], [employees]);
  const rows = useMemo(() => (employees ?? []).filter((e) => {
    if (dept !== "All" && e.department !== dept) return false;
    const q = search.trim().toLowerCase();
    if (q && !e.name.toLowerCase().includes(q) && !e.title.toLowerCase().includes(q)) return false;
    return true;
  }), [employees, search, dept]);

  return (
    <>
      <PageHeader title="Directory" breadcrumb="Home / Directory" />
      <Card>
        <div className="mb-4 flex flex-col gap-3 sm:flex-row">
          <div className="relative flex-1">
            <Search size={16} className="absolute left-3 top-1/2 -translate-y-1/2 text-text-secondary" />
            <input value={search} onChange={(e) => setSearch(e.target.value)} placeholder="Search name or title"
              className="h-10 w-full rounded-control border border-border pl-9 pr-3 text-sm" />
          </div>
          <select value={dept} onChange={(e) => setDept(e.target.value)} className="h-10 rounded-control border border-border px-3 text-sm">
            {departments.map((d) => <option key={d} value={d}>{d === "All" ? "All departments" : d}</option>)}
          </select>
        </div>
        {isLoading ? (
          <SkeletonLoader rows={8} />
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead className="bg-background">
                <tr>
                  {["Name", "Department", "Job Title", "Manager", "Status"].map((h) => (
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
                    <td className="px-4 py-3">{e.department}</td>
                    <td className="px-4 py-3">{e.title}</td>
                    <td className="px-4 py-3 text-text-secondary">{e.managerId ? nameById.get(e.managerId) ?? "—" : "—"}</td>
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
