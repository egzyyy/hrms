import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Check } from "lucide-react";
import { api } from "@/lib/api";
import { PageHeader } from "@/components/PageHeader";
import { Card } from "@/components/Card";
import { Avatar } from "@/components/Avatar";
import { ProgressBar } from "@/components/ProgressBar";
import { SkeletonLoader } from "@/components/SkeletonLoader";

export function OnboardingPage() {
  const qc = useQueryClient();
  const { data: hires, isLoading } = useQuery({ queryKey: ["onboarding", "hires"], queryFn: () => api.onboarding.newHires() });
  const [selected, setSelected] = useState<string | null>(null);

  const { data: tasks } = useQuery({
    queryKey: ["onboarding", "tasks", selected],
    queryFn: () => api.onboarding.tasksFor(selected!),
    enabled: !!selected,
  });

  const toggle = useMutation({
    mutationFn: (taskId: string) => api.onboarding.toggleTask(taskId),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["onboarding", "tasks", selected] });
      qc.invalidateQueries({ queryKey: ["onboarding", "hires"] });
    },
  });

  const selectedHire = hires?.find((h) => h.employeeId === selected);

  return (
    <>
      <PageHeader title="Onboarding" breadcrumb="Home / Onboarding" />

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        <Card title="New Hires">
          {isLoading ? (
            <SkeletonLoader rows={5} />
          ) : (
            <ul className="space-y-1">
              {(hires ?? []).map((h) => (
                <li key={h.employeeId}>
                  <button
                    onClick={() => setSelected(h.employeeId)}
                    className={`flex w-full items-center gap-3 rounded-control p-3 text-left hover:bg-background ${selected === h.employeeId ? "bg-background" : ""}`}
                  >
                    <Avatar name={h.name} size={36} />
                    <div className="min-w-0 flex-1">
                      <div className="flex items-center justify-between">
                        <p className="truncate text-sm font-medium">{h.name}</p>
                        <span className="text-xs font-medium text-text-secondary">{h.pct}%</span>
                      </div>
                      <p className="mb-1.5 text-xs text-text-secondary">{h.title}</p>
                      <ProgressBar value={h.done} max={h.total} />
                    </div>
                  </button>
                </li>
              ))}
            </ul>
          )}
        </Card>

        <Card title={selectedHire ? `${selectedHire.name} — Checklist` : "Checklist"}>
          {!selected ? (
            <p className="py-10 text-center text-sm text-text-secondary">Select a new hire to see their tasks.</p>
          ) : (
            <ul className="space-y-2">
              {(tasks ?? []).map((t) => (
                <li key={t.id} className="flex items-start gap-3 rounded-control border border-border p-3">
                  <button
                    aria-label={t.done ? "Mark incomplete" : "Mark complete"}
                    onClick={() => toggle.mutate(t.id)}
                    disabled={toggle.isPending}
                    className={`mt-0.5 flex h-5 w-5 shrink-0 items-center justify-center rounded border ${t.done ? "border-success bg-success text-white" : "border-border"}`}
                  >
                    {t.done && <Check size={13} />}
                  </button>
                  <div>
                    <p className={`text-sm font-medium ${t.done ? "text-text-secondary line-through" : ""}`}>{t.taskName}</p>
                    <p className="text-xs text-text-secondary">{t.description}</p>
                  </div>
                </li>
              ))}
            </ul>
          )}
        </Card>
      </div>
    </>
  );
}
