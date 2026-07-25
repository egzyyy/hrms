import type { ReactNode } from "react";

export function EmptyState({ icon, message, cta }: { icon: ReactNode; message: string; cta?: ReactNode }) {
  return (
    <div className="flex flex-col items-center justify-center py-16 text-center">
      <div className="text-text-secondary mb-3">{icon}</div>
      <p className="text-sm text-text-secondary mb-4">{message}</p>
      {cta}
    </div>
  );
}
