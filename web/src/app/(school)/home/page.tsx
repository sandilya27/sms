import type { Metadata } from "next";
import Link from "next/link";
import { Empty, PageHeader } from "@/components/ui/page";
import { YearStrip } from "@/components/year-strip";
import type { Schemas } from "@/lib/api";
import { getSchool, read } from "@/lib/server";

export const metadata: Metadata = { title: "Home" };

export default async function Page() {
  const { me, can } = await getSchool();
  const years = await read<Schemas["AcademicYear"][]>("/academic-years");
  const now = new Date();
  const today = now.toISOString().slice(0, 10);
  const current = years.find((y) => y.startsOn <= today && today <= y.endsOn);
  const links = [
    { href: "/academic-years", label: "Academic years", detail: "Start and end dates for each year", show: can("academic_years:read") },
    { href: "/audit-log", label: "Audit log", detail: "Who changed what, and when", show: can("audit_logs:read") },
  ].filter((l) => l.show);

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
