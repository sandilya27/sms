import type { Metadata } from "next";
import Link from "next/link";
import { buttonVariants } from "@/components/ui/button";
import { Empty, PageHeader } from "@/components/ui/page";
import { Notice } from "@/components/ui/status";
import type { Schemas } from "@/lib/api";
import { className } from "@/lib/format";
import { read } from "@/lib/server";
import { MarksForm } from "./form";

export const metadata: Metadata = { title: "Enter marks" };

export default async function Page({ params }: PageProps<"/exams/[id]/marks/[paper]/[section]">) {
  const { id, paper, section } = await params;
  const path = `/papers/${paper}/sections/${section}/marks`;
  const sheet = await read<Schemas["MarkSheet"]>(path);
  return (
    <>
      <PageHeader title={`${sheet.subject}, ${className(sheet.section)}`} actions={<Link href={`/exams/${id}`} className={buttonVariants({ variant: "outline" })}>Back to {sheet.exam}</Link>}>
        {`Out of ${sheet.maxMarks}${sheet.internalMax ? `, and ${sheet.internalMax} for internal assessment` : ""}. Press Enter to go to the next student.`}
      </PageHeader>
      {sheet.published && <Notice tone="note" className="mb-5 max-w-4xl">These results are published, so marks are closed. A school leader can reopen the exam to correct them.</Notice>}
      {sheet.students.length === 0 ? (
        <Empty title="No students">Students appear here once the office places them in this class.</Empty>
      ) : (
        <MarksForm path={path} sheet={sheet} />
      )}
    </>
  );
}
