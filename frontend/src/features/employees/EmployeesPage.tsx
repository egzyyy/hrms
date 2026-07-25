import { useMemo, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Plus, Search } from "lucide-react";
import { api } from "@/lib/api";
import type { Role } from "@/lib/types";
import type { EmployeeInput } from "@/lib/api/types";
import { PageHeader } from "@/components/PageHeader";
import { Card } from "@/components/Card";
import { Avatar } from "@/components/Avatar";
import { StatusChip } from "@/components/StatusChip";
import { Button } from "@/components/Button";
import { Drawer } from "@/components/Drawer";
import { SkeletonLoader } from "@/components/SkeletonLoader";

const EMPTY: EmployeeInput = {
  name: "", email: "", phone: "", department: "Engineering", title: "",
  managerId: null, startDate: "2026-01-01", baseSalary: 6000, role: "employee",
};

export function EmployeesPage() {
  const qc = useQueryClient();
  const { data: employees, isLoading } = useQuery({ queryKey: ["employees"], queryFn: () => api.employees.list() });
  const [search, setSearch] = useState("");
  const [dept, setDept] = useState("All");
  const [status, setStatus] = useState("All");
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [form, setForm] = useState<EmployeeInput>(EMPTY);

  const create = useMutation({
    mutationFn: (input: EmployeeInput) => api.employees.create(input),
    onSuccess: () => { qc.invalidateQueries({ queryKey: ["employees"] }); setDrawerOpen(false); setForm(EMPTY); },
  });
  const deactivate = useMutation({
    mutationFn: (id: string) => api.employees.deactivate(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["employees"] }),
  });

  const nameById = useMemo(() => new Map((employees ?? []).map((e) => [e.id, e.name])), [employees]);
  const departments = useMemo(() => ["All", ...new Set((employees ?? []).map((e) => e.department))], [employees]);
  const managers = useMemo(() => (employees ?? []).filter((e) => e.role !== "employee"), [employees]);

  const rows = useMemo(() => {
    return (employees ?? []).filter((e) => {
      if (dept !== "All" && e.department !== dept) return false;
      if (status !== "All" && e.status !== status) return false;
      const q = search.trim().toLowerCase();
      if (q && !e.name.toLowerCase().includes(q) && !e.email.toLowerCase().includes(q)) return false;
      return true;
    });
  }, [employees, search, dept, status]);

  const formValid = form.name.trim() && form.email.trim() && form.title.trim();

  return (
    <>
      <PageHeader
        title="Employees"
        breadcrumb="Home / Employees"
        actions={<Button onClick={() => setDrawerOpen(true)}><Plus size={16} /> Add Employee</Button>}
      />

      <Card>
        <div className="mb-4 flex flex-col gap-3 sm:flex-row sm:items-center">
          <div className="relative flex-1">
            <Search size={16} className="absolute left-3 top-1/2 -translate-y-1/2 text-text-secondary" />
            <input
              value={search} onChange={(e) => setSearch(e.target.value)} placeholder="Search name or email"
              className="h-10 w-full rounded-control border border-border pl-9 pr-3 text-sm"
            />
          </div>
          <select value={dept} onChange={(e) => setDept(e.target.value)} className="h-10 rounded-control border border-border px-3 text-sm">
            {departments.map((d) => <option key={d} value={d}>{d === "All" ? "All departments" : d}</option>)}
          </select>
          <select value={status} onChange={(e) => setStatus(e.target.value)} className="h-10 rounded-control border border-border px-3 text-sm">
            {["All", "Active", "Inactive"].map((s) => <option key={s} value={s}>{s === "All" ? "All statuses" : s}</option>)}
          </select>
        </div>

        {isLoading ? (
          <SkeletonLoader rows={8} />
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead className="bg-background">
                <tr>
                  {["Name", "Email", "Department", "Job Title", "Manager", "Hire Date", "Status", ""].map((h) => (
                    <th key={h} className="px-4 py-3 text-left text-xs font-semibold text-text-secondary">{h}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {rows.map((e) => (
                  <tr key={e.id} className="border-t border-border hover:bg-background">
                    <td className="px-4 py-3">
                      <div className="flex items-center gap-3">
                        <Avatar name={e.name} size={32} />
                        <span className="font-medium">{e.name}</span>
                      </div>
                    </td>
                    <td className="px-4 py-3 text-text-secondary">{e.email}</td>
                    <td className="px-4 py-3">{e.department}</td>
                    <td className="px-4 py-3">{e.title}</td>
                    <td className="px-4 py-3 text-text-secondary">{e.managerId ? nameById.get(e.managerId) ?? "—" : "—"}</td>
                    <td className="px-4 py-3 text-text-secondary">{e.startDate}</td>
                    <td className="px-4 py-3"><StatusChip status={e.status} /></td>
                    <td className="px-4 py-3 text-right">
                      {e.status === "Active" && (
                        <button
                          onClick={() => deactivate.mutate(e.id)} disabled={deactivate.isPending}
                          className="text-xs font-medium text-danger hover:underline disabled:opacity-50"
                        >
                          Deactivate
                        </button>
                      )}
                    </td>
                  </tr>
                ))}
                {rows.length === 0 && (
                  <tr><td colSpan={8} className="px-4 py-10 text-center text-sm text-text-secondary">No employees match your filters.</td></tr>
                )}
              </tbody>
            </table>
          </div>
        )}
      </Card>

      {drawerOpen && (
        <Drawer
          title="Add Employee"
          onClose={() => setDrawerOpen(false)}
          footer={
            <>
              <Button variant="secondary" onClick={() => setDrawerOpen(false)}>Cancel</Button>
              <Button disabled={!formValid || create.isPending} onClick={() => create.mutate(form)}>
                {create.isPending ? "Saving…" : "Save"}
              </Button>
            </>
          }
        >
          <div className="space-y-4">
            <Field label="Full name"><input className="field" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} /></Field>
            <Field label="Email"><input className="field" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} /></Field>
            <Field label="Phone"><input className="field" value={form.phone} onChange={(e) => setForm({ ...form, phone: e.target.value })} /></Field>
            <Field label="Department">
              <input className="field" value={form.department} onChange={(e) => setForm({ ...form, department: e.target.value })} />
            </Field>
            <Field label="Job title"><input className="field" value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} /></Field>
            <Field label="Manager">
              <select className="field" value={form.managerId ?? ""} onChange={(e) => setForm({ ...form, managerId: e.target.value || null })}>
                <option value="">— None —</option>
                {managers.map((m) => <option key={m.id} value={m.id}>{m.name}</option>)}
              </select>
            </Field>
            <Field label="Hire date"><input type="date" className="field" value={form.startDate} onChange={(e) => setForm({ ...form, startDate: e.target.value })} /></Field>
            <Field label="Base salary (RM)"><input type="number" className="field" value={form.baseSalary} onChange={(e) => setForm({ ...form, baseSalary: Number(e.target.value) })} /></Field>
            <Field label="Role">
              <select className="field" value={form.role} onChange={(e) => setForm({ ...form, role: e.target.value as Role })}>
                {(["employee", "manager", "admin"] as Role[]).map((r) => <option key={r} value={r}>{r}</option>)}
              </select>
            </Field>
          </div>
        </Drawer>
      )}
    </>
  );
}

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <label className="block">
      <span className="mb-1 block text-sm font-medium">{label}</span>
      {children}
    </label>
  );
}
