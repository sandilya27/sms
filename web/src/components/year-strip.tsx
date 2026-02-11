import type { Schemas } from "@/lib/api";

const day = 86_400_000;
const show = (d: Date, o: Intl.DateTimeFormatOptions) => d.toLocaleDateString("en-GB", { timeZone: "UTC", ...o });

/** An academic year as a row of months, filled up to today. */
export function YearStrip({ year, today }: { year: Schemas["AcademicYear"]; today: Date }) {
  const start = new Date(year.startsOn);
  const finish = new Date(new Date(year.endsOn).getTime() + day); // midnight after the last day
  const months: { at: Date; days: number }[] = [];
  for (let at = start; at < finish; ) {
    const next = new Date(Math.min(Date.UTC(at.getUTCFullYear(), at.getUTCMonth() + 1, 1), finish.getTime()));
    months.push({ at, days: (next.getTime() - at.getTime()) / day });
    at = next;
  }
  const done = `${((today.getTime() - start.getTime()) / (finish.getTime() - start.getTime())) * 100}%`;
  const left = Math.ceil((finish.getTime() - today.getTime()) / day);

  return (
    <section>
      <div className="mb-3 flex flex-wrap items-baseline justify-between gap-x-6">
        <h2 className="text-lg font-semibold">Academic year {year.name}</h2>
        <p className="text-ink-soft">
          {left} {left === 1 ? "day" : "days"} left, ends {show(new Date(year.endsOn), { day: "numeric", month: "long", year: "numeric" })}
        </p>
      </div>
      <div aria-hidden>
        <div className="relative flex h-10 rounded-md bg-rule">
          <div className="absolute inset-y-0 left-0 rounded-l-md bg-school" style={{ width: done }} />
          {months.map((m) => (
            <span key={m.at.getTime()} style={{ flexGrow: m.days }} className="relative basis-0 border-r border-paper last:border-0" />
          ))}
          <span style={{ left: done }} className="absolute -inset-y-1 w-1 -translate-x-1/2 bg-stripe outline-2 outline-paper" />
        </div>
        <div className="mt-1.5 flex text-xs font-semibold">
          {months.map((m) => (
            <span key={m.at.getTime()} style={{ flexGrow: m.days }} className={"min-w-0 basis-0 " + (m.at > today ? "text-ink-soft" : "")}>
              <span className="sm:hidden">{show(m.at, { month: "narrow" })}</span>
              <span className="hidden sm:inline">{show(m.at, { month: "short" })}</span>
            </span>
          ))}
        </div>
      </div>
    </section>
  );
}
