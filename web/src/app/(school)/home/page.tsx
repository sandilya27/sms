import type { Metadata } from "next";
import Link from "next/link";
import { Empty, PageHeader } from "@/components/ui/page";
import { YearStrip } from "@/components/year-strip";
import type { Schemas } from "@/lib/api";
import { className, showTime, today as todayInIndia } from "@/lib/format";
import { navFor } from "@/lib/nav";
import { getSchool, read } from "@/lib/server";

export const metadata: Metadata = { title: "Home" };

export default async function Page() {
  const { me, school, can } = await getSchool();
  const years = await read<Schemas["AcademicYear"][]>("/academic-years");
  const now = new Date();
  const today = now.toISOString().slice(0, 10);
  const current = years.find((y) => y.startsOn <= today && today <= y.endsOn);
  const links = navFor(can, school.roles);

  return (
    <>
      <PageHeader title={now.toLocaleDateString("en-GB", { weekday: "long", day: "numeric", month: "long", timeZone: "UTC" })}>
        Welcome, {me.name}.
      </PageHeader>
      {current ? (
        <YearStrip year={current} today={now} />
      ) : (
        <Empty title="No academic year is running">
          {can("academic_years:create")
            ? <><Link href="/academic-years" className="text-ink underline">Add the current year</Link>. Classes, attendance and fees are all filed under it.</>
            : "Your school's admin needs to add the current year."}
        </Empty>
      )}
      <Today can={can} />
      <section className="mt-12 max-w-2xl">
        <h2 className="border-b-2 border-ink pb-2 text-lg font-semibold">Go to</h2>
        <ul>
          {links.map((l) => (
            <li key={l.href} className="border-b border-rule">
              <Link href={l.href} className="flex min-h-12 flex-wrap items-center gap-x-6 py-2 hover:bg-wash">
                <span className="w-40 text-base font-semibold">{l.label}</span>
                <span className="text-ink-soft">{l.detail}</span>
              </Link>
            </li>
          ))}
        </ul>
      </section>
    </>
  );
}

/** What is waiting for this person, and the latest news. */
async function Today({ can }: { can: (permission: string) => boolean }) {
  const date = todayInIndia();
  const [day, waiting, news] = await Promise.all([
    can("attendance:manage") ? read<Schemas["RegisterDay"]>(`/registers?date=${date}`) : null,
    can("leave:decide") ? read<Schemas["LeavePage"]>("/leave?waiting=true") : null,
    read<Schemas["AnnouncementPage"]>("/announcements"),
  ]);
  const sunday = new Date(date).getUTCDay() === 0;
  const open = sunday ? [] : (day?.registers ?? []).filter((r) => r.yours && !r.takenAt);
  const jobs = [
    ...(open.length > 8 ? [{ href: "/attendance", text: `${open.length} registers to take` }] : open.map((r) => ({
      href: `/attendance/${r.sectionId}?date=${date}${r.periodId ? `&period=${r.periodId}` : ""}`,
      text: `Take attendance for ${className(r.section)}${r.period && `, ${r.period} at ${showTime(r.startsAt)}`}`,
    }))),
    ...(waiting?.total ? [{ href: "/leave", text: `${waiting.total} leave ${waiting.total === 1 ? "request" : "requests"} to decide` }] : []),
  ];
  const lists = [
    { title: "To do today", items: jobs },
    { title: "News", items: news.announcements.slice(0, 3).map((a) => ({ href: "/announcements", text: a.title })) },
  ].filter((l) => l.items.length);
  return lists.map((l) => (
    <section key={l.title} className="mt-12 max-w-2xl">
      <h2 className="border-b-2 border-ink pb-2 text-lg font-semibold">{l.title}</h2>
      <ul>
        {l.items.map((i, n) => <li key={n} className="border-b border-rule"><Link href={i.href} className="flex min-h-12 items-center py-2 text-base font-semibold hover:bg-wash">{i.text}</Link></li>)}
      </ul>
    </section>
  ));
}
