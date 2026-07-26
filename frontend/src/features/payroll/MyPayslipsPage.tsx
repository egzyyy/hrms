import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api";
import { useAuth } from "@/lib/auth/AuthContext";
import type { MyPayslip } from "@/lib/api/types";
import { PageHeader } from "@/components/PageHeader";
import { Card } from "@/components/Card";
import { Button } from "@/components/Button";
import { Modal } from "@/components/Modal";
import { SkeletonLoader } from "@/components/SkeletonLoader";

const money = (n: number) => `RM ${n.toLocaleString("en-MY")}`;

export function MyPayslipsPage() {
  const { session } = useAuth();
  const employeeId = session!.employeeId;
  const { data, isLoading } = useQuery({ queryKey: ["payslips", employeeId], queryFn: () => api.payroll.myPayslips(employeeId) });
  const [open, setOpen] = useState<MyPayslip | null>(null);

  return (
    <>
      <PageHeader title="Payroll" breadcrumb="Home / Payroll" />
      <Card title="My Payslips">
        {isLoading ? (
          <SkeletonLoader rows={4} />
        ) : (data ?? []).length === 0 ? (
          <p className="py-10 text-center text-sm text-text-secondary">No payslips yet.</p>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead className="bg-background">
                <tr>
                  {["Period", "Gross", "Deductions", "Net Pay", ""].map((h, i) => (
                    <th key={h} className={`px-4 py-3 text-xs font-semibold text-text-secondary ${i === 0 || i === 4 ? "text-left" : "text-right"}`}>{h}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {(data ?? []).map((p) => (
                  <tr key={p.id} className="border-t border-border hover:bg-background">
                    <td className="px-4 py-3 font-medium">{p.period}</td>
                    <td className="px-4 py-3 text-right text-text-secondary">{money(p.gross)}</td>
                    <td className="px-4 py-3 text-right text-text-secondary">-{money(p.deductions)}</td>
                    <td className="px-4 py-3 text-right font-semibold">{money(p.netPay)}</td>
                    <td className="px-4 py-3"><button onClick={() => setOpen(p)} className="text-xs font-medium text-primary hover:underline">View</button></td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>

      {open && (
        <Modal
          title={`Payslip — ${open.period}`}
          onClose={() => setOpen(null)}
          footer={<Button variant="secondary" onClick={() => setOpen(null)}>Close</Button>}
        >
          <div className="space-y-4 text-sm">
            <div>
              <p className="mb-2 text-xs font-semibold uppercase text-text-secondary">Earnings</p>
              <Row label="Base pay" value={money(open.basePay)} />
              <Row label="Allowances" value={money(open.allowances)} />
              <Row label="Gross" value={money(open.gross)} bold />
            </div>
            <div>
              <p className="mb-2 text-xs font-semibold uppercase text-text-secondary">Deductions</p>
              <Row label="Statutory (11%)" value={`-${money(open.deductions)}`} />
            </div>
            <div className="border-t border-border pt-3">
              <Row label="Net Pay" value={money(open.netPay)} bold />
            </div>
          </div>
        </Modal>
      )}
    </>
  );
}

function Row({ label, value, bold }: { label: string; value: string; bold?: boolean }) {
  return (
    <div className="flex justify-between py-1">
      <span className="text-text-secondary">{label}</span>
      <span className={bold ? "font-semibold" : ""}>{value}</span>
    </div>
  );
}
