import { useMemo, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Check, X } from "lucide-react";
import { api } from "@/lib/api";
import { PageHeader } from "@/components/PageHeader";
import { Card } from "@/components/Card";
import { Avatar } from "@/components/Avatar";
import { StatusChip } from "@/components/StatusChip";
import { SkeletonLoader } from "@/components/SkeletonLoader";

export function LeaveManagementPage() {
  const qc = useQueryClient();
  const { data, isLoading } = useQuery({ queryKey: ["leave", "all"], queryFn: () => api.leave.listAll() });
  const [status, setStatus] = useState("All");
  const [type, setType] = useState("All");

  const decide = useMutation({
    mutationFn: ({ id, action }: { id: string; action: "approve" | "reject" }) =>
      action === "approve" ? api.leave.approve(id) : api.leave.reject(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["leave", "all"] }),
  });

  const rows = useMemo(() => {
    return (data ?? []).filter((r) => {
      if (status !== "All" && r.request.status !== status) return false;
      if (type !== "All" && r.request.type !== type) return false;
      return true;
    });
  }, [data, status, type]);

  return (
    <>
      <PageHeader title="Leave Management" breadcrumb="Home / Leave" />

      <Card>
        <div className="mb-4 flex flex-col gap-3 sm:flex-row">
          <select value={status} onChange={(e) => setStatus(e.target.value)} className="h-10 rounded-control border border-border px-3 text-sm">
            {["All", "Pending", "Approved", "Rejected"].map((s) => <option key={s} value={s}>{s === "All" ? "All statuses" : s}</option>)}
          </select>
          <select value={type} onChange={(e) => setType(e.target.value)} className="h-10 rounded-control border border-border px-3 text-sm">
            {["All", "Annual", "Sick", "Unpaid"].map((t) => <option key={t} value={t}>{t === "All" ? "All types" : t}</option>)}
          </select>
        </div>

        {isLoading ? (
          <SkeletonLoader rows={6} />
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead className="bg-background">
                <tr>
                  {["Employee", "Type", "Dates", "Days", "Reason", "Status", "Actions"].map((h) => (
                    <th key={h} className="px-4 py-3 text-left text-xs font-semibold text-text-secondary">{h}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {rows.map(({ request, employeeName, employeeDept }) => (
                  <tr key={request.id} className="border-t border-border hover:bg-background">
                    <td className="px-4 py-3">
                      <div className="flex items-center gap-3">
                        <Avatar name={employeeName} size={32} />
                        <div>
                          <p className="font-medium">{employeeName}</p>
                          <p className="text-xs text-text-secondary">{employeeDept}</p>
                        </div>
                      </div>
                    </td>
                    <td className="px-4 py-3">{request.type}</td>
                    <td className="px-4 py-3 text-text-secondary">{request.startDate} → {request.endDate}</td>
                    <td className="px-4 py-3">{request.days}</td>
                    <td className="px-4 py-3 max-w-[200px] truncate text-text-secondary">{request.reason}</td>
                    <td className="px-4 py-3"><StatusChip status={request.status} /></td>
                    <td className="px-4 py-3">
                      {request.status === "Pending" ? (
                        <div className="flex gap-1.5">
                          <button aria-label="Approve" disabled={decide.isPending} onClick={() => decide.mutate({ id: request.id, action: "approve" })}
                            className="flex h-8 w-8 items-center justify-center rounded-control bg-success-bg text-success hover:opacity-80 disabled:opacity-50"><Check size={16} /></button>
                          <button aria-label="Reject" disabled={decide.isPending} onClick={() => decide.mutate({ id: request.id, action: "reject" })}
                            className="flex h-8 w-8 items-center justify-center rounded-control bg-danger-bg text-danger hover:opacity-80 disabled:opacity-50"><X size={16} /></button>
                        </div>
                      ) : (
                        <span className="text-xs text-text-secondary">—</span>
                      )}
                    </td>
                  </tr>
                ))}
                {rows.length === 0 && (
                  <tr><td colSpan={7} className="px-4 py-10 text-center text-sm text-text-secondary">No leave requests match your filters.</td></tr>
                )}
              </tbody>
            </table>
          </div>
        )}
      </Card>
    </>
  );
}
