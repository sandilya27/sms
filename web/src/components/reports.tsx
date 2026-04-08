import { Tabs } from "@/components/tabs";
import { cn } from "@/lib/utils";

/** The reports this person may open. */
export function reportsFor(can: (permission: string) => boolean): [string, string][] {
  return ([["/reports/attendance", "Attendance", "attendance:report"], ["/reports/fees", "Fees", "fees:report"], ["/reports/exams", "Exams", "exams:report"]] as const)
    .filter(([, , permission]) => can(permission)).map(([href, name]) => [href, name]);
}

export const ReportTabs = ({ can, current }: { can: (permission: string) => boolean; current: string }) => <Tabs label="Reports" tabs={reportsFor(can)} current={current} />;

/** A percentage as a bar from zero, with its number. */
export function Share({ percent, className }: { percent: number; className?: string }) {
  return (
    <span className={cn("flex min-w-32 items-center gap-3", className)}>
      <span aria-hidden className="h-2 min-w-12 flex-1 bg-school-wash"><span className="block h-full rounded-r-[3px] bg-school" style={{ width: `${Math.min(100, percent)}%` }} /></span>
      <span className="w-13 text-right font-medium">{percent}%</span>
    </span>
  );
}

/** The few numbers that sum up a report, in one line. */
export function Figures({ items }: { items: [name: string, value: string, detail?: string][] }) {
  return (
    <dl className="mb-6 grid grid-cols-2 overflow-clip rounded-lg border bg-paper md:flex">
      {items.map(([name, value, detail]) => (
        <div key={name} className="flex-1 border-rule p-4 not-first:border-l max-md:nth-[2n+1]:border-l-0 max-md:last:odd:col-span-2 max-md:nth-[n+3]:border-t sm:px-5">
          <dt className="text-ink-soft">{name}</dt>
          <dd className="mt-0.5 text-xl font-semibold tracking-[-0.02em]">{value}{detail && <span className="block text-xs font-normal tracking-normal text-ink-soft">{detail}</span>}</dd>
        </div>
      ))}
    </dl>
  );
}
