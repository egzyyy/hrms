import type { ReactNode } from "react";

export function PageHeader({ title, breadcrumb, actions }: { title: string; breadcrumb?: string; actions?: ReactNode }) {
  return (
    <div className="flex items-center justify-between mb-6">
      <div>
        {breadcrumb && <p className="text-xs text-text-secondary">{breadcrumb}</p>}
        <h1 className="text-2xl font-semibold">{title}</h1>
      </div>
      {actions && <div className="flex gap-2">{actions}</div>}
    </div>
  );
}
