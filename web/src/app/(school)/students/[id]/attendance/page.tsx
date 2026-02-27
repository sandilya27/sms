import type { Metadata } from "next";
import Link from "next/link";
import { AttendanceSummary } from "@/components/attendance-summary";
import { PageHeader } from "@/components/ui/page";
import type { Schemas } from "@/lib/api";
import { read } from "@/lib/server";

export const metadata: Metadata = { title: "Attendance" };

export default async function Page({ params }: PageProps<"/students/[id]/attendance">) {
  const { id } = await params;
  const [person, summary] = await Promise.all([read<Schemas["Student"]>(`/students/${id}`), read<Schemas["Summary"]>(`/students/${id}/attendance`)]);
  return (
    <>
      <PageHeader title="Attendance"><Link href={`/students/${id}`} className="underline">{person.name}</Link></PageHeader>
      <AttendanceSummary summary={summary} />
    </>
  );
}
