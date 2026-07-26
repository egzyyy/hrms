import { useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { AlertTriangle, Star } from "lucide-react";
import { api } from "@/lib/api";
import type { PerformanceRating } from "@/lib/api/types";
import { PageHeader } from "@/components/PageHeader";
import { Card } from "@/components/Card";
import { Avatar } from "@/components/Avatar";
import { Button } from "@/components/Button";
import { Modal } from "@/components/Modal";
import { ProgressBar } from "@/components/ProgressBar";
import { SkeletonLoader } from "@/components/SkeletonLoader";

const RATING_STYLE: Record<PerformanceRating, string> = {
  "Good": "bg-success-bg text-success",
  "Average": "bg-warning-bg text-warning",
  "Needs attention": "bg-danger-bg text-danger",
};

function RatingBadge({ rating }: { rating: PerformanceRating }) {
  return <span className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ${RATING_STYLE[rating]}`}>{rating}</span>;
}

export function AdminPerformancePage() {
  const { data, isLoading } = useQuery({ queryKey: ["performance"], queryFn: () => api.performance.list() });
  const [filter, setFilter] = useState("All");
  const [openId, setOpenId] = useState<string | null>(null);

  const rows = useMemo(() => (data ?? []).filter((p) => filter === "All" || p.rating === filter), [data, filter]);
  const flaggedCount = (data ?? []).filter((p) => p.flagged).length;

  return (
    <>
      <PageHeader title="Performance" breadcrumb="Home / Performance" />

      {flaggedCount > 0 && (
        <div className="mb-6 flex items-center gap-2 rounded-card border border-danger/30 bg-danger-bg px-4 py-3 text-sm text-danger">
          <AlertTriangle size={16} />
          {flaggedCount} employee{flaggedCount === 1 ? "" : "s"} flagged as needing attention based on attendance, work, and manager reports.
        </div>
      )}

      <Card>
        <div className="mb-4">
          <select value={filter} onChange={(e) => setFilter(e.target.value)} className="h-10 rounded-control border border-border px-3 text-sm">
            {["All", "Needs attention", "Average", "Good"].map((s) => <option key={s} value={s}>{s === "All" ? "All ratings" : s}</option>)}
          </select>
        </div>
        {isLoading ? (
          <SkeletonLoader rows={8} />
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead className="bg-background">
                <tr>
                  {["Employee", "Attendance", "Work", "Overall", "Rating", ""].map((h) => (
                    <th key={h} className="px-4 py-3 text-left text-xs font-semibold text-text-secondary">{h}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {rows.map((p) => (
                  <tr key={p.employeeId} className="border-t border-border hover:bg-background">
                    <td className="px-4 py-3">
                      <div className="flex items-center gap-3">
                        <Avatar name={p.name} size={32} />
                        <div>
                          <div className="flex items-center gap-1.5">
                            <span className="font-medium">{p.name}</span>
                            {p.flagged && p.hasManagerReport && <AlertTriangle size={14} className="text-danger" />}
                          </div>
                          <p className="text-xs text-text-secondary">{p.department}</p>
                        </div>
                      </div>
                    </td>
                    <td className="px-4 py-3 w-40"><ScoreCell value={p.attendanceScore} /></td>
                    <td className="px-4 py-3 w-40"><ScoreCell value={p.workScore} /></td>
                    <td className="px-4 py-3 font-semibold">{p.overallScore}</td>
                    <td className="px-4 py-3"><RatingBadge rating={p.rating} /></td>
                    <td className="px-4 py-3"><Button variant="secondary" onClick={() => setOpenId(p.employeeId)}>View</Button></td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>

      {openId && <PerformanceDetailModal employeeId={openId} onClose={() => setOpenId(null)} />}
    </>
  );
}

function ScoreCell({ value }: { value: number }) {
  const color = value >= 75 ? "bg-success" : value >= 62 ? "bg-warning" : "bg-danger";
  return (
    <div className="flex items-center gap-2">
      <ProgressBar value={value} max={100} color={color} />
      <span className="w-8 text-right text-xs text-text-secondary">{value}</span>
    </div>
  );
}

function PerformanceDetailModal({ employeeId, onClose }: { employeeId: string; onClose: () => void }) {
  const { data, isLoading } = useQuery({ queryKey: ["performance", employeeId], queryFn: () => api.performance.get(employeeId) });

  return (
    <Modal title={data ? `${data.name} — Performance` : "Performance"} onClose={onClose} footer={<Button variant="secondary" onClick={onClose}>Close</Button>}>
      {isLoading || !data ? (
        <SkeletonLoader rows={4} />
      ) : (
        <div className="space-y-4 text-sm">
          <div className="flex items-center gap-3">
            <Avatar name={data.name} size={44} />
            <div>
              <p className="font-semibold">{data.name}</p>
              <p className="text-xs text-text-secondary">{data.title} · {data.department}</p>
            </div>
            <span className={`ml-auto inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ${RATING_STYLE[data.rating]}`}>{data.rating}</span>
          </div>

          <div className="grid grid-cols-3 gap-3 text-center">
            <Metric label="Attendance" value={data.attendanceScore} />
            <Metric label="Work" value={data.workScore} />
            <Metric label="Overall" value={data.overallScore} strong />
          </div>

          {data.reviews.length > 0 ? (
            <div>
              <p className="mb-2 text-xs font-semibold uppercase text-text-secondary">Manager report</p>
              {data.reviews.map((r) => (
                <div key={r.id} className="mb-3 rounded-control border border-border p-3">
                  <div className="mb-2 flex items-center justify-between">
                    <span className="text-xs text-text-secondary">{r.cycle}</span>
                    <div className="flex gap-2">
                      {Object.entries(r.ratings).map(([k, v]) => (
                        <span key={k} className="flex items-center gap-0.5 text-xs text-text-secondary">
                          {k[0]}<Star size={11} className="text-warning" fill="currentColor" />{v}
                        </span>
                      ))}
                    </div>
                  </div>
                  <p className="text-text-primary">{r.comments}</p>
                  {r.improvements && <p className="mt-1 text-xs text-danger">Improve: {r.improvements}</p>}
                </div>
              ))}
            </div>
          ) : (
            <p className="text-xs text-text-secondary">No manager review on file yet.</p>
          )}

          <div className="rounded-control bg-background p-3">
            <p className="text-xs font-semibold uppercase text-text-secondary">Recommendation</p>
            <p className="mt-1">{data.recommendation}</p>
          </div>
        </div>
      )}
    </Modal>
  );
}

function Metric({ label, value, strong }: { label: string; value: number; strong?: boolean }) {
  return (
    <div className="rounded-control bg-background p-3">
      <p className={`${strong ? "text-2xl" : "text-xl"} font-bold`}>{value}</p>
      <p className="text-xs text-text-secondary">{label}</p>
    </div>
  );
}
