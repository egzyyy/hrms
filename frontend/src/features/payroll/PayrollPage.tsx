import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api";
import { PageHeader } from "@/components/PageHeader";
import { Card } from "@/components/Card";
import { Button } from "@/components/Button";
import { Modal } from "@/components/Modal";
import { StatusChip } from "@/components/StatusChip";
import { SkeletonLoader } from "@/components/SkeletonLoader";

const PERIODS = ["2026-07", "2026-08", "2026-09"];
const money = (n: number) => `RM ${n.toLocaleString("en-MY")}`;

export function PayrollPage() {
  const qc = useQueryClient();
  const [period, setPeriod] = useState(PERIODS[0]);
  const [confirming, setConfirming] = useState(false);

  const { data: draft, isLoading } = useQuery({ queryKey: ["payroll", "draft", period], queryFn: () => api.payroll.draft(period) });
  const { data: history } = useQuery({ queryKey: ["payroll", "history"], queryFn: () => api.payroll.history() });

  const run = useMutation({
    mutationFn: () => api.payroll.run(period),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["payroll"] });
      setConfirming(false);
    },
  });

  return (
    <>
      <PageHeader
        title="Payroll"
        breadcrumb="Home / Payroll"
        actions={
          <div className="flex gap-2">
            <select value={period} onChange={(e) => setPeriod(e.target.value)} className="h-10 rounded-control border border-border px-3 text-sm">
              {PERIODS.map((p) => <option key={p} value={p}>{p}</option>)}
            </select>
            <Button disabled={!draft || draft.alreadyRun} onClick={() => setConfirming(true)}>
              {draft?.alreadyRun ? "Already Run" : "Run Payroll"}
            </Button>
          </div>
        }
      />

      <Card title={`Draft — ${period}`} className="mb-6">
        {isLoading || !draft ? (
          <SkeletonLoader rows={6} />
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead className="bg-background">
                <tr>
                  {["Employee", "Base", "Allowances", "Deductions", "Net Pay"].map((h, i) => (
                    <th key={h} className={`px-4 py-3 text-xs font-semibold text-text-secondary ${i === 0 ? "text-left" : "text-right"}`}>{h}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {draft.rows.slice(0, 12).map((r) => (
                  <tr key={r.employeeId} className="border-t border-border hover:bg-background">
                    <td className="px-4 py-3 font-medium">{r.name}</td>
                    <td className="px-4 py-3 text-right text-text-secondary">{money(r.base)}</td>
                    <td className="px-4 py-3 text-right text-text-secondary">{money(r.allowances)}</td>
                    <td className="px-4 py-3 text-right text-text-secondary">-{money(r.deductions)}</td>
                    <td className="px-4 py-3 text-right font-semibold">{money(r.net)}</td>
                  </tr>
                ))}
              </tbody>
              <tfoot>
                <tr className="border-t-2 border-border bg-background">
                  <td className="px-4 py-3 font-semibold" colSpan={4}>Total cost ({draft.rows.length} employees{draft.rows.length > 12 ? ", showing 12" : ""})</td>
                  <td className="px-4 py-3 text-right font-bold">{money(draft.totalCost)}</td>
                </tr>
              </tfoot>
            </table>
          </div>
        )}
      </Card>

      <Card title="Payroll History">
        <div className="overflow-x-auto">
          <table className="w-full text-sm">
            <thead className="bg-background">
              <tr>
                {["Period", "Date Run", "Headcount", "Total Cost", "Status"].map((h) => (
                  <th key={h} className="px-4 py-3 text-left text-xs font-semibold text-text-secondary">{h}</th>
                ))}
              </tr>
            </thead>
            <tbody>
              {(history ?? []).map((r) => (
                <tr key={r.id} className="border-t border-border hover:bg-background">
                  <td className="px-4 py-3 font-medium">{r.period}</td>
                  <td className="px-4 py-3 text-text-secondary">{r.runDate}</td>
                  <td className="px-4 py-3">{r.headcount}</td>
                  <td className="px-4 py-3">{money(r.totalCost)}</td>
                  <td className="px-4 py-3"><StatusChip status={r.status} /></td>
                </tr>
              ))}
              {(history ?? []).length === 0 && (
                <tr><td colSpan={5} className="px-4 py-10 text-center text-sm text-text-secondary">No payroll runs yet.</td></tr>
              )}
            </tbody>
          </table>
        </div>
      </Card>

      {confirming && draft && (
        <Modal
          title="Run Payroll"
          onClose={() => setConfirming(false)}
          footer={
            <>
              <Button variant="secondary" onClick={() => setConfirming(false)}>Cancel</Button>
              <Button disabled={run.isPending} onClick={() => run.mutate()}>{run.isPending ? "Running…" : "Confirm & Run"}</Button>
            </>
          }
        >
          <p className="text-sm text-text-secondary">You're about to run payroll for:</p>
          <ul className="mt-3 space-y-2 text-sm">
            <li className="flex justify-between"><span className="text-text-secondary">Period</span><span className="font-medium">{period}</span></li>
            <li className="flex justify-between"><span className="text-text-secondary">Headcount</span><span className="font-medium">{draft.rows.length}</span></li>
            <li className="flex justify-between"><span className="text-text-secondary">Total cost</span><span className="font-semibold">{money(draft.totalCost)}</span></li>
          </ul>
          {run.isError && <p className="mt-3 text-sm text-danger">{(run.error as Error).message}</p>}
        </Modal>
      )}
    </>
  );
}
