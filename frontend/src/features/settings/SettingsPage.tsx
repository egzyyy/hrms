import { useEffect, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api";
import type { LeaveType } from "@/lib/types";
import { PageHeader } from "@/components/PageHeader";
import { Card } from "@/components/Card";
import { Button } from "@/components/Button";
import { SkeletonLoader } from "@/components/SkeletonLoader";

export function SettingsPage() {
  const qc = useQueryClient();
  const { data, isLoading } = useQuery({ queryKey: ["policies"], queryFn: () => api.policies.list() });
  const [draft, setDraft] = useState<Record<string, number>>({});

  useEffect(() => {
    if (data) setDraft(Object.fromEntries(data.map((p) => [p.type, p.entitlement])));
  }, [data]);

  const update = useMutation({
    mutationFn: ({ type, entitlement }: { type: LeaveType; entitlement: number }) => api.policies.update(type, entitlement),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["policies"] }),
  });

  return (
    <>
      <PageHeader title="Settings" breadcrumb="Home / Settings" />

      <Card title="Leave Policies">
        <p className="mb-4 text-sm text-text-secondary">Configure the annual entitlement (days) for each leave type.</p>
        {isLoading || !data ? (
          <SkeletonLoader rows={3} />
        ) : (
          <ul className="divide-y divide-border">
            {data.map((p) => {
              const value = draft[p.type] ?? p.entitlement;
              const dirty = value !== p.entitlement;
              return (
                <li key={p.type} className="flex items-center gap-4 py-3">
                  <span className="w-32 font-medium">{p.type}</span>
                  <input
                    type="number" min={0} value={value}
                    onChange={(e) => setDraft({ ...draft, [p.type]: Number(e.target.value) })}
                    className="h-10 w-28 rounded-control border border-border px-3 text-sm"
                  />
                  <span className="text-sm text-text-secondary">days / year</span>
                  <Button
                    className="ml-auto"
                    variant={dirty ? "primary" : "secondary"}
                    disabled={!dirty || update.isPending}
                    onClick={() => update.mutate({ type: p.type, entitlement: value })}
                  >
                    Save
                  </Button>
                </li>
              );
            })}
          </ul>
        )}
      </Card>
    </>
  );
}
