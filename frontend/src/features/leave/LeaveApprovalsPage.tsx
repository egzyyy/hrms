import { useMemo, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { AlertTriangle } from "lucide-react";
import { api } from "@/lib/api";
import { useAuth } from "@/lib/auth/AuthContext";
import type { TeamLeaveItem } from "@/lib/api/types";
import { PageHeader } from "@/components/PageHeader";
import { Card } from "@/components/Card";
import { Avatar } from "@/components/Avatar";
import { StatusChip } from "@/components/StatusChip";
import { Button } from "@/components/Button";
import { Modal } from "@/components/Modal";
import { SkeletonLoader } from "@/components/SkeletonLoader";

export function LeaveApprovalsPage({ embedded = false }: { embedded?: boolean } = {}) {
  const { session } = useAuth();
  const approverId = session!.employeeId;
  const qc = useQueryClient();
  const [tab, setTab] = useState<"Pending" | "History">("Pending");
  const [rejecting, setRejecting] = useState<TeamLeaveItem | null>(null);
  const [comment, setComment] = useState("");

  const { data, isLoading } = useQuery({ queryKey: ["leave", "team", approverId], queryFn: () => api.leave.teamRequests(approverId) });

  const invalidate = () => qc.invalidateQueries({ queryKey: ["leave", "team", approverId] });
  const approve = useMutation({ mutationFn: (id: string) => api.leave.approve(id), onSuccess: invalidate });
  const reject = useMutation({
    mutationFn: ({ id, note }: { id: string; note: string }) => api.leave.reject(id, note),
    onSuccess: () => { invalidate(); setRejecting(null); setComment(""); },
  });

  const rows = useMemo(() => {
    return (data ?? []).filter((r) => tab === "Pending" ? r.request.status === "Pending" : r.request.status !== "Pending");
  }, [data, tab]);

  return (
    <>
      {!embedded && <PageHeader title="Leave Approvals" breadcrumb="Home / Leave" />}

      <div className="mb-4 flex gap-1 border-b border-border">
        {(["Pending", "History"] as const).map((t) => (
          <button key={t} onClick={() => setTab(t)}
            className={`-mb-px border-b-2 px-4 py-2 text-sm font-medium ${tab === t ? "border-primary text-primary" : "border-transparent text-text-secondary hover:text-text-primary"}`}>
            {t}
          </button>
        ))}
      </div>

      {isLoading ? (
        <SkeletonLoader rows={4} />
      ) : rows.length === 0 ? (
        <Card><p className="py-10 text-center text-sm text-text-secondary">No {tab.toLowerCase()} requests.</p></Card>
      ) : (
        <div className="space-y-3">
          {rows.map((item) => (
            <Card key={item.request.id}>
              <div className="flex flex-col gap-4 sm:flex-row sm:items-center">
                <Avatar name={item.employeeName} size={40} />
                <div className="min-w-0 flex-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="font-medium">{item.employeeName}</span>
                    <span className="text-xs text-text-secondary">{item.employeeDept}</span>
                    <StatusChip status={item.request.status} />
                  </div>
                  <p className="mt-1 text-sm text-text-secondary">
                    {item.request.type} · {item.request.startDate} → {item.request.endDate} · {item.request.days} day(s)
                  </p>
                  <p className="mt-1 text-sm">{item.request.reason}</p>
                  <p className="mt-1 text-xs text-text-secondary">
                    Remaining {item.request.type.toLowerCase()} balance: {item.remaining}/{item.entitlement} days
                  </p>
                  {item.conflictCount > 0 && (
                    <p className="mt-1 flex items-center gap-1 text-xs text-warning">
                      <AlertTriangle size={13} /> {item.conflictCount} other team member(s) off in this range.
                    </p>
                  )}
                  {item.request.note && <p className="mt-1 text-xs text-danger">Rejected: {item.request.note}</p>}
                </div>
                {item.request.status === "Pending" && (
                  <div className="flex gap-2">
                    <Button disabled={approve.isPending} onClick={() => approve.mutate(item.request.id)}>Approve</Button>
                    <Button variant="destructive" onClick={() => { setRejecting(item); setComment(""); }}>Reject</Button>
                  </div>
                )}
              </div>
            </Card>
          ))}
        </div>
      )}

      {rejecting && (
        <Modal
          title={`Reject ${rejecting.employeeName}'s request`}
          onClose={() => setRejecting(null)}
          footer={
            <>
              <Button variant="secondary" onClick={() => setRejecting(null)}>Cancel</Button>
              <Button variant="destructive" disabled={!comment.trim() || reject.isPending}
                onClick={() => reject.mutate({ id: rejecting.request.id, note: comment.trim() })}>
                {reject.isPending ? "Rejecting…" : "Reject"}
              </Button>
            </>
          }
        >
          <label className="block text-sm font-medium">Reason for rejection <span className="text-danger">*</span></label>
          <textarea
            value={comment} onChange={(e) => setComment(e.target.value)} rows={3}
            placeholder="Explain why this request is being rejected"
            className="mt-1 w-full rounded-control border border-border p-3 text-sm"
          />
        </Modal>
      )}
    </>
  );
}
