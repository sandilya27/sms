import type { Metadata } from "next";
import Link from "next/link";
import { buttonVariants } from "@/components/ui/button";
import { Empty, PageHeader, Panel } from "@/components/ui/page";
import { Tag } from "@/components/ui/status";
import type { Schemas } from "@/lib/api";
import { className, showDate, showDay, showTime } from "@/lib/format";
import { read } from "@/lib/server";
import { cn } from "@/lib/utils";

export const metadata: Metadata = { title: "Results" };

export default async function Page({ params, searchParams }: PageProps<"/students/[id]/results">) {
  const { id } = await params;
  const wanted = (await searchParams).card;
  const { student, cards, upcoming } = await read<Schemas["StudentResults"]>(`/students/${id}/results`);
  const chosen = cards.find((c) => c.id === wanted) ?? cards[0];
  const card = chosen && (await read<Schemas["ReportCard"]>(`/report-cards/${chosen.id}`));
  return (
    <>
      <PageHeader title="Results"><Link href={`/students/${id}`} className="underline">{student}</Link></PageHeader>
      <div className="grid items-start gap-5 xl:grid-cols-[minmax(0,1fr)_22rem]">
        {card ? <Card card={card} /> : <Empty title="No report cards yet">They appear here as soon as the school publishes an exam&apos;s results.</Empty>}
        <div className="grid gap-5">
          {upcoming.length > 0 && (
            <Panel title="Coming papers" flush>
              <ul className="divide-y">
                {upcoming.map((p) => (
                  <li key={p.exam + p.subject} className="flex justify-between gap-4 px-5 py-3">
                    <span className="font-medium">{p.subject}<span className="block font-normal text-ink-soft">{p.exam}, {p.maxMarks} marks</span></span>
                    <span className="text-right text-ink-soft">{showDay(p.date)}<span className="block">{showTime(p.startsAt)} to {showTime(p.endsAt)}</span></span>
                  </li>
                ))}
              </ul>
            </Panel>
          )}
          {cards.length > 1 && (
            <Panel title="Report cards" flush>
              <ul className="divide-y">
                {cards.map((c) => (
                  <li key={c.id}>
                    <Link href={`/students/${id}/results?card=${c.id}`} aria-current={c === chosen ? "page" : undefined} className={cn("flex min-h-12 items-center justify-between gap-4 px-5 py-2.5 transition-colors duration-100 hover:bg-wash", c === chosen && "bg-school-wash")}>
                      <span><span className="block font-medium">{c.exam}</span><span className="text-ink-soft">{c.year}</span></span><span className="font-semibold">{c.percent}%</span>
                    </Link>
                  </li>
                ))}
              </ul>
            </Panel>
          )}
        </div>
      </div>
    </>
  );
}

function Card({ card }: { card: Schemas["ReportCard"] }) {
  const again = card.subjects.filter((s) => !s.passed).map((s) => s.subject);
  return (
    <section className="overflow-clip rounded-lg border bg-paper">
      <div className="flex flex-wrap items-start justify-between gap-4 px-5 pt-5">
        <div>
          <h2 className="text-lg font-semibold">{card.exam}</h2>
          <p className="text-ink-soft">{className(card.section)}, {card.year}. Issued on {showDate(card.issuedOn)}</p>
        </div>
        {/* A PDF from the API, so not a page of this site. */}
        <a href={`/api/v1/report-cards/${card.id}/pdf`} target="_blank" className={buttonVariants()}>Open PDF</a>
      </div>
      <dl className="flex flex-wrap gap-x-10 gap-y-3 px-5 py-5">
        <div><dt className="text-ink-soft">Percentage</dt><dd className="text-2xl font-semibold tracking-[-0.02em]">{card.percent}%</dd></div>
        <div><dt className="text-ink-soft">Grade</dt><dd className="text-2xl font-semibold tracking-[-0.02em]">{card.grade}</dd></div>
        {card.days > 0 && <div><dt className="text-ink-soft">Attendance</dt><dd className="text-2xl font-semibold tracking-[-0.02em]">{Math.round((card.attended / card.days) * 100)}%</dd></div>}
      </dl>
      <table aria-label={`Marks in ${card.exam}`} className="w-full border-y text-sm">
        <thead className="bg-wash text-xs text-ink-soft">
          <tr><th scope="col" className="h-10 px-5 text-left font-medium">Subject</th><th scope="col" className="px-2 text-right font-medium">Marks</th><th scope="col" className="px-5 text-right font-medium">Grade</th></tr>
        </thead>
        <tbody className="divide-y">
          {card.subjects.map((s) => (
            <tr key={s.subject}>
              <th scope="row" className="px-5 py-3 text-left font-medium">{s.subject}{s.internalMax > 0 && <span className="block text-xs font-normal text-ink-soft">{s.absent ? "Absent" : `Exam ${s.score} / ${s.maxMarks}`}, internal {s.internal} / {s.internalMax}</span>}</th>
              <td className="px-2 text-right whitespace-nowrap">{s.absent && !s.internalMax ? "Absent" : `${s.total} / ${s.maxMarks + s.internalMax}`}</td>
              <td className={cn("px-5 text-right font-semibold", !s.passed && "text-bad")}>{s.grade}</td>
            </tr>
          ))}
          <tr className="bg-school-wash font-semibold"><th scope="row" className="px-5 py-3 text-left">Total</th><td className="px-2 text-right whitespace-nowrap">{card.total} / {card.outOf}</td><td className="px-5 text-right">{card.grade}</td></tr>
        </tbody>
      </table>
      <div className="grid justify-items-start gap-3 px-5 py-5">
        {card.passed ? <Tag tone="good">Passed every subject</Tag> : <Tag tone="warn">{`Needs to improve in ${again.join(", ")}`}</Tag>}
        {card.remark && <div><p className="text-ink-soft">{card.classTeacher ? `Remark from ${card.classTeacher}` : "Class teacher's remark"}</p><p className="max-w-[65ch] text-base">{card.remark}</p></div>}
      </div>
    </section>
  );
}
