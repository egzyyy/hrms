import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Star } from "lucide-react";
import { api } from "@/lib/api";
import { useAuth } from "@/lib/auth/AuthContext";
import type { Review } from "@/lib/types";
import { PageHeader } from "@/components/PageHeader";
import { Card } from "@/components/Card";
import { StatusChip } from "@/components/StatusChip";
import { Button } from "@/components/Button";
import { Modal } from "@/components/Modal";
import { SkeletonLoader } from "@/components/SkeletonLoader";

export function EmployeeReviewsPage() {
  const { session } = useAuth();
  const employeeId = session!.employeeId;
  const qc = useQueryClient();
  const { data, isLoading } = useQuery({ queryKey: ["reviews", "mine", employeeId], queryFn: () => api.reviews.forEmployee(employeeId) });
  const [open, setOpen] = useState<Review | null>(null);

  const acknowledge = useMutation({
    mutationFn: (id: string) => api.reviews.acknowledge(id),
    onSuccess: (updated) => { qc.invalidateQueries({ queryKey: ["reviews", "mine", employeeId] }); setOpen(updated); },
  });

  return (
    <>
      <PageHeader title="Performance" breadcrumb="Home / Performance" />
      <Card title="My Reviews">
        {isLoading ? (
          <SkeletonLoader rows={4} />
        ) : (data ?? []).length === 0 ? (
          <p className="py-10 text-center text-sm text-text-secondary">No performance reviews yet.</p>
        ) : (
          <ul className="divide-y divide-border">
            {(data ?? []).map((r) => (
              <li key={r.id} className="flex items-center gap-3 py-3">
                <div className="flex-1">
                  <p className="font-medium">Review — {r.cycle}</p>
                  <p className="text-xs text-text-secondary">Overall: {avg(r.ratings).toFixed(1)} / 5</p>
                </div>
                <StatusChip status={r.status} />
                <Button variant="secondary" onClick={() => setOpen(r)}>View</Button>
              </li>
            ))}
          </ul>
        )}
      </Card>

      {open && (
        <Modal
          title={`Review — ${open.cycle}`}
          onClose={() => setOpen(null)}
          footer={
            open.status === "Submitted" ? (
              <>
                <Button variant="secondary" onClick={() => setOpen(null)}>Close</Button>
                <Button disabled={acknowledge.isPending} onClick={() => acknowledge.mutate(open.id)}>{acknowledge.isPending ? "…" : "Acknowledge"}</Button>
              </>
            ) : (
              <Button variant="secondary" onClick={() => setOpen(null)}>Close</Button>
            )
          }
        >
          <div className="space-y-4 text-sm">
            <div className="flex items-center gap-2">
              <StatusChip status={open.status} />
              {open.status === "Acknowledged" && <span className="text-xs text-text-secondary">You have acknowledged this review.</span>}
            </div>
            <div>
              <p className="mb-2 text-xs font-semibold uppercase text-text-secondary">Ratings</p>
              <div className="space-y-2">
                {Object.entries(open.ratings).map(([k, v]) => (
                  <div key={k} className="flex items-center justify-between">
                    <span className="text-text-secondary">{k}</span>
                    <div className="flex gap-0.5">
                      {[1, 2, 3, 4, 5].map((n) => (
                        <Star key={n} size={16} className={n <= v ? "text-warning" : "text-border"} fill={n <= v ? "currentColor" : "none"} />
                      ))}
                    </div>
                  </div>
                ))}
              </div>
            </div>
            <Field label="Strengths" value={open.strengths} />
            <Field label="Areas to improve" value={open.improvements} />
            <Field label="Overall comments" value={open.comments} />
          </div>
        </Modal>
      )}
    </>
  );
}

function avg(ratings: Record<string, number>) {
  const vals = Object.values(ratings);
  return vals.length ? vals.reduce((s, n) => s + n, 0) / vals.length : 0;
}

function Field({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <p className="mb-1 text-xs font-semibold uppercase text-text-secondary">{label}</p>
      <p className="text-text-primary">{value || "—"}</p>
    </div>
  );
}
