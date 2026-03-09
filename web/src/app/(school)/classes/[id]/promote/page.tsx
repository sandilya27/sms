import type { Metadata } from "next";
import Link from "next/link";
import { ActionButton } from "@/components/action-button";
import { buttonVariants } from "@/components/ui/button";
import { Empty, PageHeader } from "@/components/ui/page";
import type { Schemas } from "@/lib/api";
import { className } from "@/lib/format";
import { read } from "@/lib/server";
import { PromoteForm } from "./form";

export const metadata: Metadata = { title: "Move to next year" };

export default async function Page({ params }: PageProps<"/classes/[id]/promote">) {
  const { id } = await params;
  const p = await read<Schemas["Promotion"]>(`/sections/${id}/promotion`);
  return (
    <>
      <PageHeader title={`Move ${className(p.section)} to next year`} actions={<Link href={`/classes/${id}`} className={buttonVariants({ variant: "outline" })}>Back to {className(p.section)}</Link>}>
        {p.nextYear ? `From ${p.year} to ${p.nextYear}. ` : ""}Their place this year stays as it is, so attendance and marks carry on until the year ends.
      </PageHeader>
      {!p.nextYearId ? (
        <Empty title={`There is no year after ${p.year} yet`}><Link href="/academic-years" className="link">Add the next academic year</Link>, then come back to place these students.</Empty>
      ) : p.sections.length === 0 ? (
        <Empty title={`${p.nextYear} has no sections for these students`}>
          <span className="flex flex-wrap items-center gap-3">Start with a copy of this year&apos;s, or <Link href={`/classes?year=${p.nextYearId}`} className="link">add them yourself</Link>. <ActionButton method="POST" path={`/academic-years/${p.nextYearId}/copy-sections`}>Copy this year&apos;s sections</ActionButton></span>
        </Empty>
      ) : p.students.length === 0 ? (
        <Empty title="No students">Everyone in this section has left.</Empty>
      ) : (
        <PromoteForm path={`/sections/${id}/promotion`} promotion={p} />
      )}
    </>
  );
}
