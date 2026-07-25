import { useState, type ReactNode } from "react";

/** A header icon button that toggles a dropdown panel, with a click-away overlay. */
export function HeaderMenu({ trigger, badge, width = "w-80", children }: {
  trigger: ReactNode; badge?: number; width?: string; children: (close: () => void) => ReactNode;
}) {
  const [open, setOpen] = useState(false);
  const close = () => setOpen(false);
  return (
    <div className="relative">
      <button
        onClick={() => setOpen((o) => !o)}
        className="relative flex h-10 w-10 items-center justify-center rounded-full text-text-secondary hover:bg-background"
      >
        {trigger}
        {badge != null && badge > 0 && (
          <span className="absolute right-1.5 top-1.5 flex h-4 min-w-4 items-center justify-center rounded-full bg-danger px-1 text-[10px] font-semibold text-white">
            {badge > 9 ? "9+" : badge}
          </span>
        )}
      </button>
      {open && (
        <>
          <div className="fixed inset-0 z-40" onClick={close} />
          <div className={`absolute right-0 z-50 mt-2 ${width} overflow-hidden rounded-card border border-border bg-surface shadow-lg`}>
            {children(close)}
          </div>
        </>
      )}
    </div>
  );
}
