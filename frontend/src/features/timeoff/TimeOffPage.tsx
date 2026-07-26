import { useState } from "react";
import { PageHeader } from "@/components/PageHeader";
import { LeaveApprovalsPage } from "@/features/leave/LeaveApprovalsPage";
import { TeamAttendancePage } from "@/features/attendance/TeamAttendancePage";

/** Manager "Time Off": leave approvals and team attendance under one menu. */
export function TimeOffPage() {
  const [tab, setTab] = useState<"Approvals" | "Team Attendance">("Approvals");

  return (
    <>
      <PageHeader title="Time Off" breadcrumb="Home / Time Off" />

      <div className="mb-5 flex gap-1 border-b border-border">
        {(["Approvals", "Team Attendance"] as const).map((t) => (
          <button key={t} onClick={() => setTab(t)}
            className={`-mb-px border-b-2 px-4 py-2 text-sm font-medium ${tab === t ? "border-primary text-primary" : "border-transparent text-text-secondary hover:text-text-primary"}`}>
            {t}
          </button>
        ))}
      </div>

      {tab === "Approvals" ? <LeaveApprovalsPage embedded /> : <TeamAttendancePage embedded />}
    </>
  );
}
