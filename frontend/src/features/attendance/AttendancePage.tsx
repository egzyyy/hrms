import { useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api";
import { PageHeader } from "@/components/PageHeader";
import { Card } from "@/components/Card";
import { Avatar } from "@/components/Avatar";
import { StatusChip } from "@/components/StatusChip";
import { SkeletonLoader } from "@/components/SkeletonLoader";

export function AttendancePage() {
  const today = new Date().toISOString().slice(0, 10);
  const [date, setDate] = useState(today);
  const [dept, setDept] = useState("All");
  const { data, isLoading } = useQuery({ queryKey: ["attendance", "today"], queryFn: () => api.attendance.listForToday() });

  const departments = useMemo(() => ["All", ...new Set((data ?? []).map((r) => r.department))], [data]);
  const rows = useMemo(() => (data ?? []).filter((r) => dept === "All" || r.department === dept), [data, dept]);
  const counts = useMemo(() => {
    const c = { Present: 0, "On-leave": 0, Absent: 0 };
    for (const r of data ?? []) c[r.status]++;
    return c;
  }, [data]);

  return (
    <>
      <PageHeader
        title="Attendance"
        breadcrumb="Home / Attendance"
        actions={<input type="date" value={date} onChange={(e) => setDate(e.target.value)} className="h-10 rounded-control border border-border px-3 text-sm" />}
      />

      <div className="mb-6 grid grid-cols-3 gap-4">
        <SummaryChip label="Present" value={counts.Present} tone="text-success bg-success-bg" />
        <SummaryChip label="On leave" value={counts["On-leave"]} tone="text-info bg-info-bg" />
        <SummaryChip label="Absent" value={counts.Absent} tone="text-danger bg-danger-bg" />
      </div>

      <Card>
        <div className="mb-4">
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
                  {["Employee", "Department", "Check In", "Check Out", "Hours", "Status"].map((h) => (
                    <th key={h} className="px-4 py-3 text-left text-xs font-semibold text-text-secondary">{h}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {rows.map((r) => (
                  <tr key={r.employeeId} className="border-t border-border hover:bg-background">
                    <td className="px-4 py-3">
                      <div className="flex items-center gap-3"><Avatar name={r.name} size={32} /><span className="font-medium">{r.name}</span></div>
                    </td>
                    <td className="px-4 py-3">{r.department}</td>
                    <td className="px-4 py-3 text-text-secondary">{r.checkIn ?? "—"}</td>
                    <td className="px-4 py-3 text-text-secondary">{r.checkOut ?? "—"}</td>
                    <td className="px-4 py-3">{r.hours || "—"}</td>
                    <td className="px-4 py-3"><StatusChip status={r.status} /></td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>
    </>
  );
}

function SummaryChip({ label, value, tone }: { label: string; value: number; tone: string }) {
  return (
    <div className="rounded-card border border-border bg-surface p-4 shadow-sm">
      <span className={`inline-flex rounded-full px-2 py-0.5 text-xs font-medium ${tone}`}>{label}</span>
      <p className="mt-2 text-2xl font-bold">{value}</p>
    </div>
  );
}
