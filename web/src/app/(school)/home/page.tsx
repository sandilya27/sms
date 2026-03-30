import type { Metadata } from "next";
import Link from "next/link";
import { percent } from "@/components/attendance-summary";
import { Avatar } from "@/components/crest";
import { CaretRightIcon, CheckCircleIcon } from "@/components/icons";
import { LocalTime } from "@/components/local-time";
import { Empty, PageHeader, Panel } from "@/components/ui/page";
import { Tag } from "@/components/ui/status";
import { YearStrip } from "@/components/year-strip";
import type { Schemas } from "@/lib/api";
import { addDays, className, rupees, showDate, showDay, showMonth, showTime, today as todayInIndia } from "@/lib/format";
import { getSchool, read } from "@/lib/server";
import { cn } from "@/lib/utils";

export const metadata: Metadata = { title: "Home" };

const row = "flex min-h-12 items-center gap-3 px-5 py-2.5 transition-colors duration-100 hover:bg-wash";

export default async function Page() {
  const { me, school, can } = await getSchool();
  const date = todayInIndia(), sunday = new Date(date).getUTCDay() === 0;
  const has = (role: string) => school.roles.includes(role);
  const office = can("classes:read") && can("employees:manage"), family = has("parent") || has("student");
  const monday = addDays(date, -((new Date(date).getUTCDay() + 6) % 7));

  const [years, news, recent, day, waiting, lessons, students, staff, dues, collected, concessions, payroll, applied, late] = await Promise.all([
    read<Schemas["AcademicYear"][]>("/academic-years"),
    read<Schemas["AnnouncementPage"]>("/announcements"),
    can("attendance:manage") ? read<Schemas["DayTotal"][]>(`/attendance/recent?date=${date}`) : [],
    can("attendance:manage") ? read<Schemas["RegisterDay"]>(`/registers?date=${date}`) : null,
    can("leave:decide") ? read<Schemas["LeavePage"]>("/leave?waiting=true") : null,
    has("teacher") ? read<Schemas["MyLesson"][]>(`/timetable/mine?from=${monday}`) : null,
    family || office ? read<Schemas["StudentPage"]>("/students") : null,
    office ? read<Schemas["EmployeePage"]>("/employees") : null,
    can("fees:report") ? read<Schemas["Overdue"][]>("/fee-dues") : null,
    can("fees:report") ? read<Schemas["Entry"][]>(`/fee-collections?from=${date.slice(0, 7)}-01&to=${date}`) : null,
    can("fees:approve") ? read<Schemas["PendingWaiver"][]>("/waivers") : null,
    can("payroll:approve") ? read<Schemas["PayrollRun"][]>("/payroll-runs") : [],
    can("admissions:manage") ? newApplications() : 0,
    can("library:manage") ? read<Schemas["LoanPage"]>("/loans?show=overdue") : null,
  ]);
  const year = years.find((y) => y.startsOn <= date && date <= y.endsOn);
  const sheets = can("marks:manage") && year ? await marksToEnter(year.id, date) : [];
  const registers = sunday ? [] : (day?.registers ?? []);

  const open = registers.filter((r) => r.yours && !r.takenAt);
  const decide = concessions?.filter((w) => w.yours).length;
  const jobs = [
    ...(open.length > 6 ? [{ href: "/attendance", text: `${open.length} registers to take`, detail: "Today" }] : open.map((r) => ({
      href: `/attendance/${r.sectionId}?date=${date}${r.periodId ? `&period=${r.periodId}` : ""}`,
      text: `Take attendance for ${className(r.section)}`, detail: r.period ? `${r.period}, ${showTime(r.startsAt)}` : "Today",
    }))),
    ...sheets,
    ...(waiting?.total ? [{ href: "/leave", text: `${waiting.total} leave ${waiting.total === 1 ? "request" : "requests"} to decide`, detail: "Waiting for you" }] : []),
    ...(decide ? [{ href: "/fees/concessions", text: `${decide} fee ${decide === 1 ? "concession" : "concessions"} to decide`, detail: "Waiting for you" }] : []),
    ...payroll.filter((p) => p.status === "submitted" && !p.submittedByMe).map((p) => ({ href: `/payroll/${p.id}`, text: `Payroll for ${showMonth(p.month)} to approve`, detail: "Waiting for you" })),
    ...(applied ? [{ href: "/admissions?status=new", text: `${applied} new ${applied === 1 ? "application" : "applications"} to review`, detail: "Admissions" }] : []),
    ...(late?.total ? [{ href: "/library/loans?show=overdue", text: `${late.total} library ${late.total === 1 ? "book" : "books"} overdue`, detail: "Library" }] : []),
  ];
  const mine = lessons?.filter((l) => l.date === date) ?? [];
  const counts = [
    ...(office && students ? [{ href: "/students", n: students.total, name: students.total === 1 ? "student" : "students" }] : []),
    ...(staff ? [{ href: "/staff", n: staff.total, name: "teachers and staff" }] : []),
  ];

  return (
    <>
      <PageHeader title={`Welcome, ${me.name}.`} actions={counts.length > 0 && (
        <ul className="flex gap-6">
          {counts.map((c) => <li key={c.href}><Link href={c.href} className="group flex items-baseline gap-1.5"><span className="text-xl font-semibold tracking-[-0.02em]">{c.n.toLocaleString("en-IN")}</span><span className="text-ink-soft group-hover:underline">{c.name}</span></Link></li>)}
        </ul>
      )}>
        {new Date(date).toLocaleDateString("en-GB", { weekday: "long", day: "numeric", month: "long", year: "numeric", timeZone: "UTC" })}
      </PageHeader>

      {!year && (
        <div className="mb-5">
          <Empty title="No academic year is running">
            {can("academic_years:create")
              ? <><Link href="/academic-years" className="text-ink underline">Add the current year</Link>. Classes, attendance and fees are all filed under it.</>
              : "Your school's admin needs to add the current year."}
          </Empty>
        </div>
      )}

      <div className="grid gap-5 xl:grid-cols-[minmax(0,1fr)_23rem]">
        <div className="grid content-start gap-5">
          {recent.length > 0 && <Attendance days={recent} own={!office && has("teacher")} />}
          {family && students?.students.map((s) => <Child key={s.id} student={s} />)}
          {lessons && (
            <Panel title="Your lessons today" flush actions={<Link href="/timetable/mine" className="link">Whole week</Link>}>
              {mine.length === 0 ? <p className="px-5 py-5 text-ink-soft">No lessons today.</p> : (
                <ol className="divide-y">
                  {mine.map((l) => (
                    <li key={l.periodId + l.sectionId} className="flex min-h-12 flex-wrap items-center gap-x-4 gap-y-1 px-5 py-2.5">
                      <span className="w-18 text-ink-soft">{showTime(l.startsAt)}</span>
                      <span className="font-medium">{l.subject || "Class teacher"}</span>
                      <span className="flex-1 text-ink-soft">{className(l.section)}</span>
                      {l.coveringFor && <Tag tone="note">{`For ${l.coveringFor}`}</Tag>}{l.coveredBy && <Tag tone="warn">{`Covered by ${l.coveredBy}`}</Tag>}
                    </li>
                  ))}
                </ol>
              )}
            </Panel>
          )}
          {office && day && registers.length > 0 && <Registers day={{ ...day, registers }} date={date} />}
          {year && <YearStrip year={year} today={new Date()} />}
        </div>

        <div className={cn("grid content-start gap-5 md:max-xl:grid-cols-2", !family && "max-xl:row-start-1")}>
          {(day || waiting || concessions || late) && (
            <Panel title="To do" flush>
              {jobs.length === 0 ? <p className="flex items-center gap-2 px-5 py-5 text-ink-soft"><CheckCircleIcon aria-hidden weight="fill" className="size-5 text-good" />Nothing is waiting for you.</p> : (
                <ul className="divide-y">
                  {jobs.map((j) => <li key={j.href}><Link href={j.href} className={row}><span className="flex-1"><span className="block font-medium">{j.text}</span><span className="text-xs text-ink-soft">{j.detail}</span></span><CaretRightIcon aria-hidden className="size-4 text-ink-soft" /></Link></li>)}
                </ul>
              )}
            </Panel>
          )}
          {dues && collected && (
            <Panel title="Fees" flush actions={<Link href="/fees" className="link">Open</Link>}>
              <ul className="divide-y">
                <li><Link href="/fees/collections" className={row}><span className="flex-1 text-ink-soft">Received this month</span><span className="font-semibold">{rupees(collected.reduce((n, e) => n + e.amount, 0))}</span></Link></li>
                <li><Link href="/fees/unpaid" className={row}><span className="flex-1 text-ink-soft">Overdue from {dues.length} {dues.length === 1 ? "student" : "students"}</span><span className="font-semibold">{rupees(dues.reduce((n, o) => n + o.amount, 0))}</span></Link></li>
              </ul>
            </Panel>
          )}
          <Panel title="News" flush actions={news.total > 0 && <Link href="/announcements" className="link">All</Link>} className="max-md:order-last">
            {news.total === 0 ? <p className="px-5 py-5 text-ink-soft">Announcements from the school appear here.</p> : (
              <ul className="divide-y">
                {news.announcements.slice(0, 3).map((a) => (
                  <li key={a.id}><Link href="/announcements" className="block px-5 py-3 transition-colors duration-100 hover:bg-wash">
                    <span className="block font-medium">{a.title}</span>
                    <span className="mt-0.5 line-clamp-2 text-ink-soft">{a.body}</span>
                    <span className="mt-1 block text-xs text-ink-soft"><LocalTime value={a.createdAt} /></span>
                  </Link></li>
                ))}
              </ul>
            )}
          </Panel>
        </div>
      </div>
    </>
  );
}

/** Exams that have begun and still lack marks this person enters. */
async function marksToEnter(year: string, date: string) {
  const begun = (await read<Schemas["ExamRow"][]>(`/academic-years/${year}/exams`)).filter((e) => !e.publishedAt && e.startsOn && e.startsOn <= date);
  const exams = await Promise.all(begun.map((e) => read<Schemas["Exam"]>(`/exams/${e.id}`)));
  return exams.flatMap((e) => {
    const left = e.sheets.filter((s) => s.yours && s.done < s.students).length;
    return left ? [{ href: `/exams/${e.id}`, text: `Enter marks for ${e.name}`, detail: `${left} mark ${left === 1 ? "sheet" : "sheets"} left` }] : [];
  });
}

/** The last three weeks as one bar a day: how many marks were absent. */
function Attendance({ days, own }: { days: Schemas["DayTotal"][]; own: boolean }) {
  const last = days[days.length - 1], away = (d: Schemas["DayTotal"]) => d.marks - d.attended;
  const most = Math.max(...days.map(away), 1);
  const share = (d: Schemas["DayTotal"]) => `${((d.attended / d.marks) * 100).toFixed(1).replace(/\.0$/, "")}%`;
  return (
    <section className="on-dark grid gap-x-10 gap-y-6 rounded-lg bg-school-deep p-5 text-white sm:p-6 md:grid-cols-[minmax(11rem,auto)_minmax(0,1fr)]">
      <div className="flex flex-col justify-between gap-4">
        <div>
          <h2 className="text-lg font-semibold">{own ? "Your classes' attendance" : "Attendance"}</h2>
          <p className="text-school-light">{showDay(last.date)}</p>
        </div>
        <p className="text-school-light"><span className="block text-3xl font-semibold tracking-[-0.03em] text-white">{share(last)}</span>{away(last)} of {last.marks} marked absent</p>
        <Link href="/attendance" className="w-fit font-medium underline decoration-white/50 hover:decoration-white">Open registers</Link>
      </div>
      <div className="min-w-0">
        <p className="mb-3 text-school-light">Marked absent each day</p>
        <ol className="flex h-36 items-end gap-1 sm:gap-1.5">
          {days.map((d) => (
            <li key={d.date} className="flex h-full min-w-0 flex-1 flex-col justify-end">
              <Link href={`/attendance?date=${d.date}`} title={`${showDay(d.date)}: ${away(d)} absent, ${share(d)} attended`} className="group flex h-full flex-col justify-end text-center text-xs text-school-light">
                <span className="mb-1 max-sm:sr-only">{away(d)}</span>
                <span className={`block min-h-0.5 rounded-t-[3px] transition-colors duration-150 group-hover:bg-white ${d === last ? "bg-white" : "bg-white/38"}`} style={{ height: `${(away(d) / most) * 72}%` }} />
                <span className="mt-1.5"><span className="sr-only">{showDay(d.date)}</span><span aria-hidden className={d === last ? "font-semibold text-white" : "max-sm:[li:nth-child(even)_&]:invisible"}>{+d.date.slice(8)}</span></span>
              </Link>
            </li>
          ))}
        </ol>
      </div>
    </section>
  );
}

function Registers({ day, date }: { day: Schemas["RegisterDay"]; date: string }) {
  const taken = day.registers.filter((r) => r.takenAt).length;
  return (
    <Panel title="Today's registers" flush actions={<span className="text-ink-soft">{taken} of {day.registers.length} taken</span>}>
      <ul className="grid sm:grid-cols-2">
        {day.registers.slice(0, 18).map((r) => (
          <li key={r.sectionId + r.periodId} className="-mb-px border-b sm:odd:border-r">
            <Link href={`/attendance/${r.sectionId}?date=${date}${r.periodId ? `&period=${r.periodId}` : ""}`} className={row}>
              <span className="flex-1"><span className="block font-medium">{className(r.section)}</span>{r.period && <span className="text-xs text-ink-soft">{r.period}, {r.subject || "class teacher"}</span>}</span>
              {r.takenAt ? <Tag tone={r.absent ? "note" : "good"}>{r.absent ? `${r.absent} absent` : "All here"}</Tag> : <Tag tone="warn">To take</Tag>}
            </Link>
          </li>
        ))}
      </ul>
      {day.registers.length > 18 && <p className="border-t px-5 py-3"><Link href="/attendance" className="link">All {day.registers.length} registers</Link></p>}
    </Panel>
  );
}

/** A child's year so far, for their family. */
async function Child({ student: s }: { student: Schemas["StudentPage"]["students"][number] }) {
  const [year, results, fees] = await Promise.all([read<Schemas["Summary"]>(`/students/${s.id}/attendance`), read<Schemas["StudentResults"]>(`/students/${s.id}/results`), read<Schemas["StudentFees"]>(`/students/${s.id}/invoices`)]);
  const unpaid = fees.invoices.filter((i) => !i.voidedAt && i.balance > 0).reverse();
  const card = results.cards[0], next = results.upcoming[0];
  const recent = year.marks.slice(0, 15).reverse();
  return (
    <section className="rounded-lg border bg-paper p-5">
      <div className="flex flex-wrap items-center gap-4">
        <Avatar name={s.name} className="size-12 text-base" />
        <div className="flex-1">
          <h2 className="text-lg font-semibold"><Link href={`/students/${s.id}`} className="hover:underline">{s.name}</Link></h2>
          <p className="text-ink-soft">{s.section ? className(s.section) : "Not in a class"}</p>
        </div>
        {year.days > 0 && <p className="text-right text-ink-soft"><span className="block text-xl font-semibold text-ink">{percent(year)}</span>attended this year</p>}
      </div>
      {recent.length > 0 && (
        <div className="mt-4 border-t pt-4">
          <p className="mb-2 text-ink-soft">Last {recent.length} school days</p>
          <ol className="flex gap-1">
            {recent.map((d) => {
              const [state, style] = d.missed ? ["absent", "bg-bad"] : d.late ? ["late", "bg-late"] : ["present", "bg-school/25"];
              return <li key={d.date} title={`${showDay(d.date)}: ${state}`} className={`h-7 flex-1 rounded-[3px] ${style}`}><span className="sr-only">{`${showDay(d.date)}: ${state}`}</span></li>;
            })}
          </ol>
          <p className="mt-2 flex flex-wrap gap-x-4 text-xs text-ink-soft">
            {[["bg-school/25", "Present"], ["bg-late", "Late"], ["bg-bad", "Absent"]].map(([c, name]) => <span key={name} className="flex items-center gap-1.5"><span aria-hidden className={`size-2.5 rounded-[2px] ${c}`} />{name}</span>)}
            <Link href={`/students/${s.id}/attendance`} className="ml-auto link">Details</Link>
          </p>
        </div>
      )}
      {(card || next || unpaid.length > 0) && (
        <ul className="mt-4 grid gap-2 border-t pt-4">
          {card && <li className="flex flex-wrap justify-between gap-x-4"><span>{card.exam}: <span className="font-semibold">{card.percent}%, grade {card.grade}</span></span><Link href={`/students/${s.id}/results`} className="link">Report card</Link></li>}
          {unpaid.length > 0 && <li className="flex flex-wrap justify-between gap-x-4"><span>Fees: <span className="font-semibold">{rupees(unpaid.reduce((n, i) => n + i.balance, 0))} to pay</span><span className={unpaid[0].dueOn < todayInIndia() ? "text-bad" : "text-ink-soft"}>, {unpaid[0].dueOn < todayInIndia() ? "was due" : "due"} on {showDate(unpaid[0].dueOn)}</span></span><Link href={unpaid.length === 1 ? `/invoices/${unpaid[0].id}` : `/students/${s.id}/fees`} className="link">See and pay</Link></li>}
          {next && <li className="text-ink-soft">Next paper: {next.subject}, {showDay(next.date)}, {showTime(next.startsAt)}</li>}
        </ul>
      )}
    </section>
  );
}

async function newApplications() {
  const { yearId } = await read<Schemas["Opening"]>("/admissions/opening");
  return yearId ? (await read<Schemas["AdmissionPage"]>(`/admissions?yearId=${yearId}&status=new`)).total : 0;
}
