import type { Metadata } from "next";
import Link from "next/link";
import { buttonVariants } from "@/components/ui/button";
import { Empty, PageHeader } from "@/components/ui/page";
import type { Schemas } from "@/lib/api";
import { className } from "@/lib/format";
import { read } from "@/lib/server";
import { cn } from "@/lib/utils";
import { PapersForm } from "./form";

export const metadata: Metadata = { title: "Papers and dates" };

export default async function Page({ params, searchParams }: PageProps<"/exams/[id]/papers">) {
  const { id } = await params;
  const wanted = (await searchParams).class;
  const [exam, classes, subjects] = await Promise.all([read<Schemas["Exam"]>(`/exams/${id}`), read<Schemas["Named"][]>("/classes"), read<Schemas["Named"][]>("/subjects")]);
  const current = classes.find((c) => c.id === wanted) ?? classes[0];
  const has = new Set(exam.papers.map((p) => p.classId));
  return (
    <>
      <PageHeader title="Papers and dates" actions={<Link href={`/exams/${id}`} className={buttonVariants({ variant: "outline" })}>Back to {exam.name}</Link>}>
        Tick what a class sits. Leave the date empty for project work or anything without a sitting.
      </PageHeader>
      {!current || subjects.length === 0 ? (
        <Empty title="Classes and subjects come first"><Link href="/classes" className="link">Add them</Link>, then come back to set the papers.</Empty>
      ) : (
        <>
          <nav aria-label="Class" className="mb-4 flex w-fit flex-wrap gap-1 rounded-md bg-school-wash p-1">
            {classes.map((c) => (
              <Link key={c.id} href={`/exams/${id}/papers?class=${c.id}`} aria-current={c === current ? "page" : undefined} className={cn("rounded-sm px-3 py-1.5 font-medium", c === current ? "bg-paper text-school inset-ring inset-ring-rule" : "text-ink-soft hover:text-ink")}>
                {className(c.name)}{!has.has(c.id) && <span className="sr-only"> (no papers)</span>}
              </Link>
            ))}
          </nav>
          <PapersForm key={current.id} exam={exam} current={current} classes={classes} subjects={subjects} />
        </>
      )}
    </>
  );
}
