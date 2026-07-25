import type { ReactNode } from "react";

export function KpiCard({ icon, label, value, trend }: { icon: ReactNode; label: string; value: string; trend?: string }) {
  return (
    <div className="bg-surface border border-border rounded-card p-5 shadow-sm">
      <div className="h-10 w-10 rounded-control bg-info-bg text-info flex items-center justify-center mb-3">{icon}</div>
      <p className="text-3xl font-bold">{value}</p>
      <p className="text-xs text-text-secondary mt-1">{label}{trend && <span className="ml-2 text-success">{trend}</span>}</p>
    </div>
  );
}
