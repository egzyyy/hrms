import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Users, CalendarClock, UserCheck, Wallet, Check, X, CircleCheck } from "lucide-react";
import { api } from "@/lib/api";
import { PageHeader } from "@/components/PageHeader";
import { KpiCard } from "@/components/KpiCard";
import { Card } from "@/components/Card";
import { Donut, type DonutSegment } from "@/components/Donut";
import { ProgressBar } from "@/components/ProgressBar";
import { SkeletonLoader } from "@/components/SkeletonLoader";

const DEPT_COLORS = ["#4F46E5", "#2563EB", "#16A34A", "#D97706", "#7C3AED", "#0891B2"];

function money(n: number): string {
  return `RM ${(n / 1000).toFixed(1)}k`;
}

export function AdminDashboard() {
  const qc = useQueryClient();
  const { data, isLoading } = useQuery({ queryKey: ["dashboard", "admin"], queryFn: () => api.dashboard.admin() });

  const decide = useMutation({
    mutationFn: ({ id, action }: { id: string; action: "approve" | "reject" }) =>
      action === "approve" ? api.leave.approve(id) : api.leave.reject(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["dashboard", "admin"] }),
  });

  if (isLoading || !data) {
    return (
      <>
        <PageHeader title="Dashboard" breadcrumb="Home" />
        <SkeletonLoader rows={6} />
      </>
    );
  }

  const segments: DonutSegment[] = data.headcountByDept.map((d, i) => ({
    label: d.department, value: d.count, color: DEPT_COLORS[i % DEPT_COLORS.length],
  }));

  return (
    <>
      <PageHeader title="Dashboard" breadcrumb="Home" />

      <div className="grid grid-cols-1 gap-6 sm:grid-cols-2 xl:grid-cols-4">
        <KpiCard icon={<Users size={20} />} label="Total Employees" value={String(data.totalEmployees)} />
        <KpiCard icon={<CalendarClock size={20} />} label="Pending Leave Requests" value={String(data.pendingLeaveCount)} />
        <KpiCard icon={<UserCheck size={20} />} label="Present Today" value={`${data.presentTodayPct}%`} />
        <KpiCard icon={<Wallet size={20} />} label="Last Payroll Cost" value={money(data.lastPayrollCost)} />
      </div>

      <div className="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-5">
        <Card title="Headcount by Department" className="lg:col-span-2">
          <Donut segments={segments} centerLabel="Total" />
        </Card>

        <Card title="Pending Leave Requests" className="lg:col-span-3">
          {data.pendingLeave.length === 0 ? (
            <p className="py-6 text-center text-sm text-text-secondary">No pending requests.</p>
          ) : (
            <ul className="divide-y divide-border">
              {data.pendingLeave.map(({ request, employeeName, employeeDept }) => (
                <li key={request.id} className="flex items-center gap-3 py-3">
                  <div className="flex h-9 w-9 items-center justify-center rounded-full bg-info-bg text-xs font-semibold text-info">
                    {employeeName.split(" ").map((p) => p[0]).slice(0, 2).join("")}
                  </div>
                  <div className="min-w-0 flex-1">
                    <p className="truncate text-sm font-medium">{employeeName}</p>
                    <p className="truncate text-xs text-text-secondary">{employeeDept} · {request.type} · {request.days}d</p>
                  </div>
                  <span className="hidden text-xs text-text-secondary sm:block">{request.startDate} → {request.endDate}</span>
                  <div className="flex gap-1.5">
                    <button
                      aria-label="Approve"
                      disabled={decide.isPending}
                      onClick={() => decide.mutate({ id: request.id, action: "approve" })}
                      className="flex h-8 w-8 items-center justify-center rounded-control bg-success-bg text-success hover:opacity-80 disabled:opacity-50"
                    >
                      <Check size={16} />
                    </button>
                    <button
                      aria-label="Reject"
                      disabled={decide.isPending}
                      onClick={() => decide.mutate({ id: request.id, action: "reject" })}
                      className="flex h-8 w-8 items-center justify-center rounded-control bg-danger-bg text-danger hover:opacity-80 disabled:opacity-50"
                    >
                      <X size={16} />
                    </button>
                  </div>
                </li>
              ))}
            </ul>
          )}
        </Card>
      </div>

      <div className="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-2">
        <Card title="Onboarding Progress">
          <ul className="space-y-4">
            {data.onboarding.map((o) => (
              <li key={o.employeeId}>
                <div className="mb-1 flex items-center justify-between text-sm">
                  <div>
                    <span className="font-medium">{o.name}</span>
                    <span className="ml-2 text-xs text-text-secondary">{o.title}</span>
                  </div>
                  <span className="text-xs font-medium text-text-secondary">{o.pct}%</span>
                </div>
                <ProgressBar value={o.done} max={o.total} />
              </li>
            ))}
          </ul>
        </Card>

        <Card title="Recent Activity">
          <ul className="space-y-4">
            {data.recentActivity.map((a) => (
              <li key={a.id} className="flex gap-3">
                <div className="mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-success-bg text-success">
                  <CircleCheck size={15} />
                </div>
                <div>
                  <p className="text-sm">{a.text}</p>
                  <p className="text-xs text-text-secondary">{a.when}</p>
                </div>
              </li>
            ))}
          </ul>
        </Card>
      </div>
    </>
  );
}
