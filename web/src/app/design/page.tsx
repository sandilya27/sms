import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Button } from "@/components/ui/button";
import { Avatar, Crest } from "@/components/crest";
import { Field } from "@/components/ui/field";
import { Input, Select } from "@/components/ui/input";
import { Empty, PageHeader } from "@/components/ui/page";
import { type AttendanceMark, Mark, Notice, Tag } from "@/components/ui/status";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { lookOf, schoolColours } from "@/lib/look";
import { Places } from "@/components/places";
import { YearStrip } from "@/components/year-strip";

export const metadata: Metadata = { title: "Design system" };

const sizes = [
  ["text-3xl font-semibold", "3xl", "Entry pages"],
  ["text-2xl font-semibold", "2xl", "Page title"],
  ["text-xl font-semibold", "xl", "Large section"],
  ["text-lg font-semibold", "lg", "Section heading"],
  ["text-base", "base", "Introductions, navigation"],
  ["text-sm", "sm", "Everything else"],
  ["text-xs font-semibold", "xs", "Table headings, tags, hints"],
];
const inks = [
  ["bg-ink", "ink"], ["bg-ink-soft", "ink-soft"], ["bg-rule-strong", "rule-strong"], ["bg-rule", "rule"], ["bg-wash", "wash"],
  ["bg-good", "good"], ["bg-bad", "bad"], ["bg-warn", "warn"], ["bg-note", "note"],
];
const p = "present", a = "absent", l = "late", e = "excused";
const register: [string, AttendanceMark[]][] = [
  ["Aarav Nair", [p, p, p, p, p, p, p, p, p, p]],
  ["Diya Kulkarni", [p, p, l, p, p, p, p, p, p, p]],
  ["Ishaan Verma", [p, a, a, a, p, p, p, p, a, p]],
  ["Mary Thomas", [p, p, p, p, p, e, e, p, p, p]],
  ["Zoya Sheikh", [p, p, p, p, p, p, p, l, p, p]],
];
const days = [2, 3, 4, 5, 6, 9, 10, 11, 12, 13];

function Section({ title, note, children }: { title: string; note: string; children: React.ReactNode }) {
  return (
    <section className="mt-16">
      <h2 className="text-xl font-semibold">{title}</h2>
      <p className="mt-1 mb-6 max-w-[65ch] text-ink-soft">{note}</p>
      {children}
    </section>
  );
}

/** Every token and component on one page. Development only; people and figures are made up. */
export default function Page() {
  if (process.env.NODE_ENV === "production") notFound();
  return (
    <main data-colours="bottle" className="mx-auto max-w-5xl px-6 py-12">
      <PageHeader title="Design system">Reuse these before making anything new. The reasons are in docs/DESIGN.md. Sample data is made up.</PageHeader>

      <Section title="School colours" note="A school picks one colour, ours or its own. The deep, solid, light and wash versions are worked out from it, dark enough for white text.">
        <ul className="grid grid-cols-2 gap-4 sm:grid-cols-4">
          {schoolColours.map((c) => (
            <li key={c} {...lookOf({ colours: c })} className="overflow-hidden rounded-lg border bg-paper">
              <div className="flex h-20 items-center gap-3 bg-school-deep px-4 text-base font-medium text-white capitalize"><Crest name={c} colours={c} />{c}</div>
              <div className="grid h-6 grid-cols-4"><span className="bg-school-strong" /><span className="bg-school" /><span className="bg-school-light" /><span className="bg-school-wash" /></div>
            </li>
          ))}
        </ul>
      </Section>

      <Section title="Neutrals and status" note="Ink does the work. Status colours mean the same thing in every school and always come with words or a letter.">
        <ul className="flex flex-wrap gap-4">
          {inks.map(([bg, name]) => <li key={name} className="w-20"><span className={`block h-12 border ${bg}`} />{name}</li>)}
        </ul>
      </Section>

      <Section title="Type" note="Geist in one family, with Geist Mono for codes and passwords. Digits share one width, so columns of figures line up.">
        <ul className="grid gap-3">
          {sizes.map(([style, name, use]) => (
            <li key={name} className="flex flex-wrap items-baseline gap-x-6"><span className="w-12 text-ink-soft">{name}</span><span className={style}>{use} 1,204.50</span></li>
          ))}
        </ul>
      </Section>

      <Section title="Buttons" note="One solid button per view, for the main action. Name what it does.">
        <div className="flex flex-wrap items-center gap-3">
          <Button>Save marks</Button><Button variant="outline">Export</Button><Button variant="ghost">Cancel</Button>
          <Button variant="destructive">Suspend school</Button><Button pending>Saving</Button><Button disabled>Unavailable</Button><Button size="sm" variant="outline">Small</Button><Avatar name="Mary Thomas" />
        </div>
      </Section>

      <Section title="Fields" note="Labels sit above. Errors say what is wrong and how to fix it.">
        <div className="grid max-w-3xl gap-6 sm:grid-cols-3">
          <Field label="Full name" hint="As on the birth certificate"><Input placeholder="Mary Thomas" /></Field>
          <Field label="Section"><Select><option>Class 7, section B</option></Select></Field>
          <Field label="Amount paid" error="Enter an amount up to 4,500."><Input defaultValue="45000" inputMode="decimal" /></Field>
        </div>
      </Section>

      <Section title="Messages" note="Tags for a state in a list, notices for the result of an action, an empty state where a list would be.">
        <div className="mb-6 flex flex-wrap gap-3"><Tag tone="good">Paid</Tag><Tag tone="bad">Overdue</Tag><Tag tone="warn">Partly paid</Tag><Tag tone="note">Upcoming</Tag></div>
        <div className="grid gap-3 sm:grid-cols-2">
          <Notice tone="good">Attendance saved for 7B.</Notice><Notice tone="bad">Receipt not saved. Check the amount and try again.</Notice>
          <Notice tone="warn">Three students have no guardian.</Notice><Notice tone="note">Marks close on Friday.</Notice>
        </div>
        <div className="mt-6"><Empty title="No books on loan">Issue a book from the catalogue and it will be listed here with its due date.</Empty></div>
      </Section>

      <Section title="Register" note="Present is quiet, so the exceptions are what you see. Every mark has a letter for people who can't tell the colours apart.">
        <Table label="Attendance, class 7B, February 2026">
          <TableHeader>
            <tr>
              <TableHead>Class 7B</TableHead>
              {days.map((d) => <TableHead key={d} className="px-1 text-center first:pl-0 last:pr-1">{d}</TableHead>)}
              <TableHead numeric>Present</TableHead>
            </tr>
          </TableHeader>
          <TableBody>
            {register.map(([name, marks]) => (
              <TableRow key={name}>
                <TableCell className="py-1 align-middle font-medium whitespace-nowrap">{name}</TableCell>
                {marks.map((m, i) => <TableCell key={i} className="px-1 py-1 text-center"><Mark value={m} /></TableCell>)}
                <TableCell numeric className="py-1 align-middle">{marks.filter((m) => m === p || m === l).length}/10</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </Section>

      <Section title="Places" note="Seats on a bus or beds in a hostel. The words carry the meaning; the bar shows it at a glance.">
        <div className="flex flex-wrap gap-10"><Places taken={11} of={32} what="seats" /><Places taken={3} of={3} what="beds" /></div>
      </Section>

      <Section title="Year strip" note="Where the school is in its year. The marker is today.">
        <YearStrip year={{ id: "", name: "2025–26", startsOn: "2025-04-01", endsOn: "2026-03-31" }} today={new Date("2026-02-13T06:00:00Z")} />
      </Section>
    </main>
  );
}
