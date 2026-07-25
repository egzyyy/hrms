import { statusVariant, type Status, type StatusVariant } from "@/lib/types";
import { cn } from "@/lib/utils";

const STYLES: Record<StatusVariant, string> = {
  success: "bg-success-bg text-success",
  warning: "bg-warning-bg text-warning",
  danger: "bg-danger-bg text-danger",
  info: "bg-info-bg text-info",
  neutral: "bg-border text-text-secondary",
};

export function StatusChip({ status }: { status: Status }) {
  return (
    <span className={cn("inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium", STYLES[statusVariant(status)])}>
      {status}
    </span>
  );
}
