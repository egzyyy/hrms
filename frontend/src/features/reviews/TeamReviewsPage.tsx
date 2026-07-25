import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Star } from "lucide-react";
import { api } from "@/lib/api";
import { useAuth } from "@/lib/auth/AuthContext";
import type { ReviewTarget } from "@/lib/api/types";
import { PageHeader } from "@/components/PageHeader";
import { Card } from "@/components/Card";
import { Avatar } from "@/components/Avatar";
import { StatusChip } from "@/components/StatusChip";
import { Button } from "@/components/Button";
import { Drawer } from "@/components/Drawer";
import { SkeletonLoader } from "@/components/SkeletonLoader";

const COMPETENCIES = ["Quality", "Communication", "Ownership"];
const PERIODS = ["2026-H2", "2026-H1"];

export function TeamReviewsPage() {
  const { session } = useAuth();
  const reviewerId = session!.employeeId;
  const qc = useQueryClient();
  const { data, isLoading } = useQuery({ queryKey: ["reviews", "reviewer", reviewerId], queryFn: () => api.reviews.listForReviewer(reviewerId) });

  const [target, setTarget] = useState<ReviewTarget | null>(null);
  const [cycle, setCycle] = useState(PERIODS[0]);
  const [ratings, setRatings] = useState<Record<string, number>>({ Quality: 3, Communication: 3, Ownership: 3 });
  const [strengths, setStrengths] = useState("");
  const [improvements, setImprovements] = useState("");
  const [comments, setComments] = useState("");

  const create = useMutation({
    mutationFn: () => api.reviews.create({ employeeId: target!.employee.id, reviewerId, cycle, ratings, strengths, improvements, comments }),
    onSuccess: () => { qc.invalidateQueries({ queryKey: ["reviews", "reviewer", reviewerId] }); closeForm(); },
  });

  function openForm(t: ReviewTarget) {
    setTarget(t);
    setCycle(PERIODS[0]);
    setRatings({ Quality: 3, Communication: 3, Ownership: 3 });
    setStrengths(""); setImprovements(""); setComments("");
  }
  function closeForm() { setTarget(null); }

  return (
    <>
      <PageHeader title="Team Reviews" breadcrumb="Home / Reviews" />

      <Card title="Direct Reports">
        {isLoading ? (
          <SkeletonLoader rows={6} />
        ) : (data ?? []).length === 0 ? (
          <p className="py-10 text-center text-sm text-text-secondary">No direct reports.</p>
        ) : (
          <ul className="divide-y divide-border">
            {(data ?? []).map((t) => (
              <li key={t.employee.id} className="flex items-center gap-3 py-3">
                <Avatar name={t.employee.name} size={36} />
                <div className="min-w-0 flex-1">
                  <p className="font-medium">{t.employee.name}</p>
                  <p className="text-xs text-text-secondary">{t.employee.title}</p>
                </div>
                {t.lastReview ? (
                  <div className="hidden text-right sm:block">
                    <p className="text-xs text-text-secondary">Last review {t.lastReview.cycle}</p>
                    <StatusChip status={t.lastReview.status} />
                  </div>
                ) : (
                  <span className="hidden text-xs text-text-secondary sm:block">No reviews yet</span>
                )}
                <Button variant="secondary" onClick={() => openForm(t)}>New Review</Button>
              </li>
            ))}
          </ul>
        )}
      </Card>

      {target && (
        <Drawer
          title={`Review — ${target.employee.name}`}
          onClose={closeForm}
          footer={
            <>
              <Button variant="secondary" onClick={closeForm}>Cancel</Button>
              <Button disabled={create.isPending} onClick={() => create.mutate()}>{create.isPending ? "Submitting…" : "Submit Review"}</Button>
            </>
          }
        >
          <div className="space-y-5">
            <label className="block">
              <span className="mb-1 block text-sm font-medium">Review period</span>
              <select className="field" value={cycle} onChange={(e) => setCycle(e.target.value)}>
                {PERIODS.map((p) => <option key={p} value={p}>{p}</option>)}
              </select>
            </label>

            <div>
              <p className="mb-2 text-sm font-medium">Ratings</p>
              <div className="space-y-3">
                {COMPETENCIES.map((c) => (
                  <div key={c} className="flex items-center justify-between">
                    <span className="text-sm text-text-secondary">{c}</span>
                    <div className="flex gap-1">
                      {[1, 2, 3, 4, 5].map((n) => (
                        <button key={n} aria-label={`${c} ${n}`} onClick={() => setRatings({ ...ratings, [c]: n })}
                          className={n <= ratings[c] ? "text-warning" : "text-border"}>
                          <Star size={20} fill={n <= ratings[c] ? "currentColor" : "none"} />
                        </button>
                      ))}
                    </div>
                  </div>
                ))}
              </div>
            </div>

            <label className="block">
              <span className="mb-1 block text-sm font-medium">Strengths</span>
              <textarea className="w-full rounded-control border border-border p-3 text-sm" rows={3} value={strengths} onChange={(e) => setStrengths(e.target.value)} />
            </label>
            <label className="block">
              <span className="mb-1 block text-sm font-medium">Areas to improve</span>
              <textarea className="w-full rounded-control border border-border p-3 text-sm" rows={3} value={improvements} onChange={(e) => setImprovements(e.target.value)} />
            </label>
            <label className="block">
              <span className="mb-1 block text-sm font-medium">Overall comments</span>
              <textarea className="w-full rounded-control border border-border p-3 text-sm" rows={3} value={comments} onChange={(e) => setComments(e.target.value)} />
            </label>
          </div>
        </Drawer>
      )}
    </>
  );
}
