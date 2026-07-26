import { useEffect, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/api";
import { useAuth } from "@/lib/auth/AuthContext";
import { PageHeader } from "@/components/PageHeader";
import { Card } from "@/components/Card";
import { Avatar } from "@/components/Avatar";
import { Button } from "@/components/Button";
import { SkeletonLoader } from "@/components/SkeletonLoader";

export function ProfileSettingsPage() {
  const { session } = useAuth();
  const employeeId = session!.employeeId;
  const qc = useQueryClient();
  const { data: emp, isLoading } = useQuery({ queryKey: ["employee", employeeId], queryFn: () => api.employees.get(employeeId) });
  const { data: employees } = useQuery({ queryKey: ["employees"], queryFn: () => api.employees.list() });

  const [phone, setPhone] = useState("");
  useEffect(() => { if (emp) setPhone(emp.phone); }, [emp]);

  const save = useMutation({
    mutationFn: () => api.employees.update(employeeId, { phone }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["employee", employeeId] }),
  });

  if (isLoading || !emp) {
    return (<><PageHeader title="Settings" breadcrumb="Home / Settings" /><SkeletonLoader rows={4} /></>);
  }

  const managerName = employees?.find((e) => e.id === emp.managerId)?.name ?? "—";
  const dirty = phone !== emp.phone;

  return (
    <>
      <PageHeader title="Settings" breadcrumb="Home / Settings" />

      <div className="mb-6 flex items-center gap-4">
        <Avatar name={emp.name} size={56} />
        <div>
          <p className="text-lg font-semibold">{emp.name}</p>
          <p className="text-sm text-text-secondary">{emp.title} · {emp.department}</p>
        </div>
      </div>

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        <Card title="Personal Information">
          <div className="space-y-4">
            <ReadField label="Full name" value={emp.name} />
            <ReadField label="Email" value={emp.email} />
            <label className="block">
              <span className="mb-1 block text-sm font-medium">Phone</span>
              <input className="field" value={phone} onChange={(e) => setPhone(e.target.value)} />
            </label>
            <div className="flex justify-end">
              <Button disabled={!dirty || save.isPending} onClick={() => save.mutate()}>{save.isPending ? "Saving…" : "Save changes"}</Button>
            </div>
          </div>
        </Card>

        <Card title="Job Information">
          <div className="space-y-4">
            <ReadField label="Department" value={emp.department} />
            <ReadField label="Job title" value={emp.title} />
            <ReadField label="Manager" value={managerName} />
            <ReadField label="Hire date" value={emp.startDate} />
            <ReadField label="Role" value={emp.role} />
          </div>
        </Card>
      </div>
    </>
  );
}

function ReadField({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <span className="mb-1 block text-sm font-medium">{label}</span>
      <p className="rounded-control bg-background px-3 py-2 text-sm capitalize text-text-secondary">{value}</p>
    </div>
  );
}
