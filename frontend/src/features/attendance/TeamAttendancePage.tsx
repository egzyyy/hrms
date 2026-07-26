import { useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api";
import { useAuth } from "@/lib/auth/AuthContext";
import { PageHeader } from "@/components/PageHeader";
import { Card } from "@/components/Card";
import { Avatar } from "@/components/Avatar";
import { StatusChip } from "@/components/StatusChip";
import { SkeletonLoader } from "@/components/SkeletonLoader";

export function TeamAttendancePage({ embedded = false }: { embedded?: boolean } = {}) {
  const { session } = useAuth();
  const managerId = session!.employeeId;
  const today = new Date().toISOString().slice(0, 10);
  const [date, setDate] = useState(today);
  const { data, isLoading } = useQuery({ queryKey: ["attendance", "team", managerId], queryFn: () => api.attendance.listForTeam(managerId) });

  const counts = useMemo(() => {
    const c = { Present: 0, "On-leave": 0, Absent: 0 };
    for (const r of data ?? []) c[r.status]++;
    return c;
  }, [data]);

  return (
    <>
      {!embedded && (
        <PageHeader
          title="Team Attendance"
          breadcrumb="Home / Attendance"
          actions={<input type="date" value={date} onChange={(e) => setDate(e.target.value)} className="h-10 rounded-control border border-border px-3 text-sm" />}
        />
      )}

      <div className="mb-6 grid grid-cols-3 gap-4">
        <SummaryChip label="Present" value={counts.Present} tone="text-success bg-success-bg" />
        <SummaryChip label="On leave" value={counts["On-leave"]} tone="text-info bg-info-bg" />
        <SummaryChip label="Absent" value={counts.Absent} tone="text-danger bg-danger-bg" />
      </div>

      <Card>
        {isLoading ? (
          <SkeletonLoader rows={6} />
        ) : (data ?? []).length === 0 ? (
          <p className="py-10 text-center text-sm text-text-secondary">No direct reports.</p>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead className="bg-background">
                <tr>
                  {["Employee", "Check In", "Check Out", "Hours", "Status"].map((h) => (
                    <th key={h} className="px-4 py-3 text-left text-xs font-semibold text-text-secondary">{h}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {(data ?? []).map((r) => (
                  <tr key={r.employeeId} className="border-t border-border hover:bg-background">
                    <td className="px-4 py-3">
                      <div className="flex items-center gap-3"><Avatar name={r.name} size={32} /><span className="font-medium">{r.name}</span></div>
                    </td>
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
