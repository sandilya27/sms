import type { Metadata } from "next";
import Link from "next/link";
import { AttendanceSummary } from "@/components/attendance-summary";
import { PageHeader } from "@/components/ui/page";
import type { Schemas } from "@/lib/api";
import { read } from "@/lib/server";

export const metadata: Metadata = { title: "Attendance" };

export default async function Page({ params }: PageProps<"/staff/[id]/attendance">) {
  const { id } = await params;
  const [person, summary] = await Promise.all([read<Schemas["Employee"]>(`/employees/${id}`), read<Schemas["Summary"]>(`/employees/${id}/attendance`)]);
  return (
    <>
      <PageHeader title="Attendance"><Link href={`/staff/${id}`} className="underline">{person.name}</Link></PageHeader>
      <AttendanceSummary summary={summary} />
    </>
  );
}
