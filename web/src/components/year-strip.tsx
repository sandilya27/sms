import type { Schemas } from "@/lib/api";

const day = 86_400_000;
const show = (d: Date, o: Intl.DateTimeFormatOptions) => d.toLocaleDateString("en-GB", { timeZone: "UTC", ...o });

/** An academic year as a row of months, filled up to today. */
export function YearStrip({ year, today }: { year: Schemas["AcademicYear"]; today: Date }) {
  const start = new Date(year.startsOn);
  const finish = new Date(new Date(year.endsOn).getTime() + day); // midnight after the last day
  const months: { at: Date; next: Date }[] = [];
  for (let at = start; at < finish; ) {
    const next = new Date(Math.min(Date.UTC(at.getUTCFullYear(), at.getUTCMonth() + 1, 1), finish.getTime()));
    months.push({ at, next });
    at = next;
  }
  const left = Math.ceil((finish.getTime() - today.getTime()) / day);
  const filled = (m: { at: Date; next: Date }) => Math.min(Math.max((today.getTime() - m.at.getTime()) / (m.next.getTime() - m.at.getTime()), 0), 1);

  return (
    <section className="rounded-lg border bg-paper px-5 py-4">
      <div className="mb-3 flex flex-wrap items-baseline justify-between gap-x-6">
        <h2 className="text-base font-semibold">Academic year {year.name}</h2>
        <p className="text-ink-soft">
          {left} {left === 1 ? "day" : "days"} left, ends {show(new Date(year.endsOn), { day: "numeric", month: "long", year: "numeric" })}
        </p>
      </div>
      <div aria-hidden className="flex gap-1">
        {months.map((m) => (
          <span key={m.at.getTime()} style={{ flexGrow: m.next.getTime() - m.at.getTime() }} className={"min-w-0 basis-0 text-xs " + (filled(m) > 0 && filled(m) < 1 ? "font-semibold text-school" : "text-ink-soft")}>
            <span className="mb-1.5 block h-2 overflow-hidden rounded-full bg-school-wash"><span className="block h-full bg-school" style={{ width: `${filled(m) * 100}%` }} /></span>
            <span className="sm:hidden">{show(m.at, { month: "narrow" })}</span>
            <span className="hidden sm:inline">{show(m.at, { month: "short" })}</span>
          </span>
        ))}
      </div>
    </section>
  );
}
