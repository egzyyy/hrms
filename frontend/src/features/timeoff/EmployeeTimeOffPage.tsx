import { useMemo, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Clock } from "lucide-react";
import { api } from "@/lib/api";
import { useAuth } from "@/lib/auth/AuthContext";
import type { LeaveType } from "@/lib/types";
import { PageHeader } from "@/components/PageHeader";
import { Card } from "@/components/Card";
import { ProgressBar } from "@/components/ProgressBar";
import { StatusChip } from "@/components/StatusChip";
import { Button } from "@/components/Button";
import { Drawer } from "@/components/Drawer";
import { SkeletonLoader } from "@/components/SkeletonLoader";

const daysInclusive = (start: string, end: string) =>
  !start || !end || end < start ? 0 : Math.round((Date.parse(end) - Date.parse(start)) / 86_400_000) + 1;
const BALANCE_COLOR: Record<string, string> = { Annual: "bg-primary", Sick: "bg-warning", Unpaid: "bg-info" };

export function EmployeeTimeOffPage() {
  const [tab, setTab] = useState<"My Leave" | "My Attendance">("My Leave");
  return (
    <>
      <PageHeader title="Time Off" breadcrumb="Home / Time Off" />
      <div className="mb-5 flex gap-1 border-b border-border">
        {(["My Leave", "My Attendance"] as const).map((t) => (
          <button key={t} onClick={() => setTab(t)}
            className={`-mb-px border-b-2 px-4 py-2 text-sm font-medium ${tab === t ? "border-primary text-primary" : "border-transparent text-text-secondary hover:text-text-primary"}`}>
            {t}
          </button>
        ))}
      </div>
      {tab === "My Leave" ? <MyLeave /> : <MyAttendance />}
    </>
  );
}

function MyLeave() {
  const { session } = useAuth();
  const employeeId = session!.employeeId;
  const qc = useQueryClient();
  const { data: balances } = useQuery({ queryKey: ["leave", "balances", employeeId], queryFn: () => api.leave.myBalances(employeeId) });
  const { data: requests, isLoading } = useQuery({ queryKey: ["leave", "mine", employeeId], queryFn: () => api.leave.myRequests(employeeId) });

  const [open, setOpen] = useState(false);
  const [type, setType] = useState<LeaveType>("Annual");
  const [start, setStart] = useState("");
  const [end, setEnd] = useState("");
  const [reason, setReason] = useState("");

  const invalidate = () => {
    qc.invalidateQueries({ queryKey: ["leave", "mine", employeeId] });
    qc.invalidateQueries({ queryKey: ["leave", "balances", employeeId] });
  };
  const submit = useMutation({
    mutationFn: () => api.leave.request({ employeeId, type, startDate: start, endDate: end, reason }),
    onSuccess: () => { invalidate(); setOpen(false); setStart(""); setEnd(""); setReason(""); setType("Annual"); },
  });
  const cancel = useMutation({ mutationFn: (id: string) => api.leave.cancel(id), onSuccess: invalidate });

  const days = daysInclusive(start, end);
  const remaining = balances?.find((b) => b.type === type)?.remaining ?? 0;
  const overBalance = type !== "Unpaid" && days > remaining;
  const valid = start && end && end >= start && reason.trim() && days > 0 && !overBalance;

  return (
    <>
      <div className="mb-6 grid grid-cols-1 gap-4 sm:grid-cols-3">
        {(balances ?? []).filter((b) => b.entitlement > 0).map((b) => (
          <Card key={b.type}>
            <div className="mb-1 flex items-center justify-between text-sm">
              <span className="font-medium">{b.type}</span>
              <span className="text-text-secondary">{b.remaining} / {b.entitlement} left</span>
            </div>
            <ProgressBar value={b.used} max={b.entitlement} color={BALANCE_COLOR[b.type] ?? "bg-primary"} />
            <p className="mt-2 text-xs text-text-secondary">{b.used} days used</p>
          </Card>
        ))}
      </div>

      <Card title="My Leave Requests" action={<Button onClick={() => setOpen(true)}>Request Leave</Button>}>
        {isLoading ? (
          <SkeletonLoader rows={4} />
        ) : (requests ?? []).length === 0 ? (
          <p className="py-10 text-center text-sm text-text-secondary">No leave requests yet — request leave to get started.</p>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead className="bg-background">
                <tr>
                  {["Type", "Dates", "Days", "Reason", "Status", "Applied", ""].map((h) => (
                    <th key={h} className="px-4 py-3 text-left text-xs font-semibold text-text-secondary">{h}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {(requests ?? []).map((r) => (
                  <tr key={r.id} className="border-t border-border hover:bg-background">
                    <td className="px-4 py-3">{r.type}</td>
                    <td className="px-4 py-3 text-text-secondary">{r.startDate} → {r.endDate}</td>
                    <td className="px-4 py-3">{r.days}</td>
                    <td className="px-4 py-3 max-w-[180px] truncate text-text-secondary">{r.reason}</td>
                    <td className="px-4 py-3"><StatusChip status={r.status} /></td>
                    <td className="px-4 py-3 text-text-secondary">{r.appliedOn}</td>
                    <td className="px-4 py-3">
                      {r.status === "Pending" && (
                        <button onClick={() => cancel.mutate(r.id)} disabled={cancel.isPending}
                          className="text-xs font-medium text-danger hover:underline disabled:opacity-50">Cancel</button>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>

      {open && (
        <Drawer
          title="Request Leave"
          onClose={() => setOpen(false)}
          footer={
            <>
              <Button variant="secondary" onClick={() => setOpen(false)}>Cancel</Button>
              <Button disabled={!valid || submit.isPending} onClick={() => submit.mutate()}>{submit.isPending ? "Submitting…" : "Submit"}</Button>
            </>
          }
        >
          <div className="space-y-4">
            <label className="block">
              <span className="mb-1 block text-sm font-medium">Leave type</span>
              <select className="field" value={type} onChange={(e) => setType(e.target.value as LeaveType)}>
                {(["Annual", "Sick", "Unpaid"] as LeaveType[]).map((t) => <option key={t} value={t}>{t}</option>)}
              </select>
            </label>
            <div className="grid grid-cols-2 gap-3">
              <label className="block"><span className="mb-1 block text-sm font-medium">Start date</span><input type="date" className="field" value={start} onChange={(e) => setStart(e.target.value)} /></label>
              <label className="block"><span className="mb-1 block text-sm font-medium">End date</span><input type="date" className="field" value={end} min={start} onChange={(e) => setEnd(e.target.value)} /></label>
            </div>
            <label className="block"><span className="mb-1 block text-sm font-medium">Reason</span>
              <textarea className="w-full rounded-control border border-border p-3 text-sm" rows={3} value={reason} onChange={(e) => setReason(e.target.value)} />
            </label>
            <div className="rounded-control bg-background p-3 text-sm">
              <div className="flex justify-between"><span className="text-text-secondary">Days requested</span><span className="font-medium">{days}</span></div>
              {type !== "Unpaid" && (
                <div className="flex justify-between"><span className="text-text-secondary">Remaining after</span>
                  <span className={overBalance ? "font-medium text-danger" : "font-medium"}>{remaining - days} / {balances?.find((b) => b.type === type)?.entitlement ?? 0}</span>
                </div>
              )}
              {overBalance && <p className="mt-1 text-xs text-danger">Insufficient {type.toLowerCase()} balance.</p>}
              {end && start && end < start && <p className="mt-1 text-xs text-danger">End date must be after start date.</p>}
            </div>
          </div>
        </Drawer>
      )}
    </>
  );
}

function MyAttendance() {
  const { session } = useAuth();
  const employeeId = session!.employeeId;
  const qc = useQueryClient();
  const { data: today } = useQuery({ queryKey: ["attendance", "today", employeeId], queryFn: () => api.attendance.today(employeeId) });
  const { data: month, isLoading } = useQuery({ queryKey: ["attendance", "month", employeeId], queryFn: () => api.attendance.myMonth(employeeId) });

  const check = useMutation({
    mutationFn: (kind: "in" | "out") => kind === "in" ? api.attendance.checkIn(employeeId) : api.attendance.checkOut(employeeId),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["attendance", "today", employeeId] }),
  });

  const counts = useMemo(() => {
    const c = { Present: 0, "On-leave": 0, Absent: 0 };
    for (const d of month ?? []) if (d.status in c) c[d.status as keyof typeof c]++;
    return c;
  }, [month]);

  return (
    <>
      <div className="mb-6 grid grid-cols-1 gap-6 lg:grid-cols-3">
        <Card title="Today" action={<Clock size={18} className="text-info" />}>
          <p className="text-2xl font-bold">{new Date().toLocaleDateString("en-GB", { weekday: "long", day: "numeric", month: "short" })}</p>
          {today?.checkedInAt && <p className="mt-1 text-xs text-text-secondary">Checked in {today.checkedInAt}{today.checkedOutAt && ` · out ${today.checkedOutAt}`}</p>}
          <button
            disabled={check.isPending || !!today?.checkedOutAt}
            onClick={() => check.mutate(today?.checkedInAt ? "out" : "in")}
            className="mt-4 h-10 w-full rounded-control bg-primary font-medium text-white hover:bg-primary-hover disabled:opacity-50">
            {today?.checkedOutAt ? "Done for today" : today?.checkedInAt ? "Check Out" : "Check In"}
          </button>
        </Card>
        <div className="grid grid-cols-3 gap-4 lg:col-span-2">
          <SummaryChip label="Present" value={counts.Present} tone="text-success bg-success-bg" />
          <SummaryChip label="Leave" value={counts["On-leave"]} tone="text-info bg-info-bg" />
          <SummaryChip label="Absent" value={counts.Absent} tone="text-danger bg-danger-bg" />
        </div>
      </div>

      <Card title="This Month">
        {isLoading ? (
          <SkeletonLoader rows={8} />
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead className="bg-background">
                <tr>{["Date", "Status", "Hours"].map((h) => <th key={h} className="px-4 py-3 text-left text-xs font-semibold text-text-secondary">{h}</th>)}</tr>
              </thead>
              <tbody>
                {(month ?? []).map((d) => (
                  <tr key={d.date} className="border-t border-border hover:bg-background">
                    <td className="px-4 py-3">{d.date}</td>
                    <td className="px-4 py-3">{d.status === "Weekend" ? <span className="text-xs text-text-secondary">Weekend</span> : <StatusChip status={d.status} />}</td>
                    <td className="px-4 py-3">{d.hours || "—"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>
    </>
  );
}

function SummaryChip({ label, value, tone }: { label: string; value: number; tone: string }) {
  return (
    <div className="rounded-card border border-border bg-surface p-4 shadow-sm">
      <span className={`inline-flex rounded-full px-2 py-0.5 text-xs font-medium ${tone}`}>{label}</span>
      <p className="mt-2 text-2xl font-bold">{value}</p>
    </div>
  );
}
