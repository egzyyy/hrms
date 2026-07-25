import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Clock, CalendarHeart, ClipboardCheck, CalendarDays } from "lucide-react";
import { api } from "@/lib/api";
import { useAuth } from "@/lib/auth/AuthContext";
import { PageHeader } from "@/components/PageHeader";
import { Card } from "@/components/Card";
import { ProgressBar } from "@/components/ProgressBar";
import { StatusChip } from "@/components/StatusChip";
import { DataTable, type Column } from "@/components/DataTable";
import { SkeletonLoader } from "@/components/SkeletonLoader";
import type { LeaveRequest } from "@/lib/types";

const BALANCE_COLOR: Record<string, string> = { Annual: "bg-primary", Sick: "bg-warning", Unpaid: "bg-info" };
const MONTHS = ["JAN", "FEB", "MAR", "APR", "MAY", "JUN", "JUL", "AUG", "SEP", "OCT", "NOV", "DEC"];
const monthAbbr = (isoDate: string) => MONTHS[Number(isoDate.slice(5, 7)) - 1] ?? "";

export function SelfDashboard() {
  const { session } = useAuth();
  const employeeId = session!.employeeId;
  const qc = useQueryClient();

  const { data, isLoading } = useQuery({
    queryKey: ["dashboard", "self", employeeId],
    queryFn: () => api.dashboard.self(employeeId),
  });

  const check = useMutation({
    mutationFn: (kind: "in" | "out") =>
      kind === "in" ? api.attendance.checkIn(employeeId) : api.attendance.checkOut(employeeId),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["dashboard", "self", employeeId] }),
  });

  if (isLoading || !data) {
    return (
      <>
        <PageHeader title="Dashboard" breadcrumb="Home" />
        <SkeletonLoader rows={6} />
      </>
    );
  }

  const { attendance, onboarding } = data;
  const columns: Column<LeaveRequest>[] = [
    { key: "type", header: "Type", render: (r) => r.type },
    { key: "dates", header: "Dates", render: (r) => `${r.startDate} → ${r.endDate}` },
    { key: "days", header: "Days", render: (r) => r.days, align: "right" },
    { key: "status", header: "Status", render: (r) => <StatusChip status={r.status} /> },
  ];

  return (
    <>
      <div className="mb-6">
        <h1 className="text-2xl font-semibold">Good day, {data.name.split(" ")[0]}</h1>
        <p className="text-sm text-text-secondary">Here's what's happening today.</p>
      </div>

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
        {/* Attendance */}
        <Card title="Attendance" action={<Clock size={18} className="text-info" />}>
          <p className="text-xs text-text-secondary">Today</p>
          <p className="text-2xl font-bold">{data.today}</p>
          {attendance.checkedInAt && (
            <p className="mt-1 text-xs text-text-secondary">
              Checked in {attendance.checkedInAt}
              {attendance.checkedOutAt && ` · out ${attendance.checkedOutAt}`}
            </p>
          )}
          <button
            disabled={check.isPending || !!attendance.checkedOutAt}
            onClick={() => check.mutate(attendance.checkedInAt ? "out" : "in")}
            className="mt-4 h-10 w-full rounded-control bg-primary font-medium text-white hover:bg-primary-hover disabled:opacity-50"
          >
            {attendance.checkedOutAt ? "Done for today" : attendance.checkedInAt ? "Check Out" : "Check In"}
          </button>
        </Card>

        {/* Leave Balance */}
        <Card title="Leave Balance" action={<CalendarHeart size={18} className="text-primary" />}>
          <ul className="space-y-4">
            {data.leaveBalances.filter((b) => b.entitlement > 0).map((b) => (
              <li key={b.type}>
                <div className="mb-1 flex items-center justify-between text-sm">
                  <span className="text-text-secondary">{b.type}</span>
                  <span className="font-medium">{b.remaining} / {b.entitlement} Days</span>
                </div>
                <ProgressBar value={b.used} max={b.entitlement} color={BALANCE_COLOR[b.type] ?? "bg-primary"} />
              </li>
            ))}
          </ul>
        </Card>

        {/* Onboarding */}
        <Card title="Onboarding" action={<ClipboardCheck size={18} className="text-success" />}>
          {onboarding.total === 0 ? (
            <p className="py-6 text-center text-sm text-text-secondary">You're all set — no onboarding tasks.</p>
          ) : (
            <>
              <p className="text-2xl font-bold">{onboarding.done}<span className="text-base font-normal text-text-secondary"> / {onboarding.total}</span></p>
              <p className="mb-3 text-xs text-text-secondary">Tasks completed</p>
              <ProgressBar value={onboarding.done} max={onboarding.total} color="bg-success" />
              <button className="mt-4 h-10 w-full rounded-control border border-border font-medium hover:bg-background">
                Continue Onboarding
              </button>
            </>
          )}
        </Card>
      </div>

      <div className="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-3">
        <Card title="My Recent Leave Requests" className="lg:col-span-2">
          {data.recentLeave.length === 0 ? (
            <p className="py-6 text-center text-sm text-text-secondary">No leave requests yet.</p>
          ) : (
            <DataTable columns={columns} rows={data.recentLeave} />
          )}
        </Card>

        <Card title="Upcoming Holidays" action={<CalendarDays size={18} className="text-text-secondary" />}>
          <ul className="space-y-3">
            {data.holidays.map((h) => (
              <li key={h.date} className="flex items-center gap-3">
                <div className="flex h-11 w-11 shrink-0 flex-col items-center justify-center rounded-control bg-background text-center">
                  <span className="text-[10px] font-semibold uppercase text-text-secondary">{monthAbbr(h.date)}</span>
                  <span className="text-sm font-bold leading-none">{h.date.slice(8, 10)}</span>
                </div>
                <div>
                  <p className="text-sm font-medium">{h.label}</p>
                  <p className="text-xs text-text-secondary">{h.weekday}</p>
                </div>
              </li>
            ))}
          </ul>
        </Card>
      </div>
    </>
  );
}
