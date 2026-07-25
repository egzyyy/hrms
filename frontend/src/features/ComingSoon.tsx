import { PageHeader } from "@/components/PageHeader";
import { EmptyState } from "@/components/EmptyState";
import { Hammer } from "lucide-react";

export function ComingSoon({ title }: { title: string }) {
  return (
    <>
      <PageHeader title={title} breadcrumb="Home" />
      <EmptyState icon={<Hammer size={28} />} message="This view is coming next. The admin experience is available now." />
    </>
  );
}
