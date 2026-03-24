import { Tabs } from "@/components/tabs";
import { Tag, type Tone } from "@/components/ui/status";
import type { Schemas } from "@/lib/api";
import { rupees, showDate } from "@/lib/format";

const tabs: [string, string][] = [["/payroll", "Months"], ["/payroll/salaries", "Salaries"], ["/payslips", "My payslips"]];

/** The parts of payroll. */
export const PayrollTabs = ({ current }: { current: string }) => <Tabs label="Payroll" tabs={tabs} current={current} />;

const states: Record<Schemas["PayrollRun"]["status"], [Tone, string]> = { draft: ["note", "Draft"], submitted: ["warn", "Waiting for approval"], approved: ["good", "Approved"] };

export function RunState({ run }: { run: Pick<Schemas["PayrollRun"], "status" | "paidOn"> }) {
  if (run.paidOn) return <Tag tone="good">{`Paid ${showDate(run.paidOn)}`}</Tag>;
  return <Tag tone={states[run.status][0]}>{states[run.status][1]}</Tag>;
}

export const showDays = (n: number) => `${n.toLocaleString("en-IN")} ${n === 1 ? "day" : "days"}`;

type Line = Schemas["PayLine"] & { extra?: boolean };

/** Earnings and deductions side by side, as on the printed payslip. */
export function PayTable({ lines }: { lines: Line[] }) {
  return (
    <div className="grid items-start gap-x-10 gap-y-6 sm:grid-cols-2">
      {([["earning", "Earnings"], ["deduction", "Deductions"]] as const).map(([kind, name]) => {
        const own = lines.filter((l) => l.kind === kind);
        return (
          <table key={kind} aria-label={name} className="w-full">
            <thead><tr className="border-b"><th scope="col" className="pb-2 text-left font-semibold">{name}</th><th scope="col" className="pb-2 text-right font-semibold">{rupees(own.reduce((n, l) => n + l.amount, 0))}</th></tr></thead>
            <tbody>
              {own.length === 0 && <tr><td colSpan={2} className="py-2.5 text-ink-soft">None</td></tr>}
              {own.map((l, i) => <tr key={i} className="border-b border-rule last:border-0"><th scope="row" className="py-2.5 text-left font-normal">{l.name}{l.extra && <span className="block text-xs text-ink-soft">This month only</span>}</th><td className="py-2.5 text-right align-top">{rupees(l.amount)}</td></tr>)}
            </tbody>
          </table>
        );
      })}
    </div>
  );
}

export function TakeHome({ amount, name = "Take-home pay" }: { amount: number; name?: string }) {
  return <p className="mt-5 flex items-baseline justify-between gap-4 rounded-md bg-school-wash px-4 py-3 font-semibold"><span>{name}</span><span className="text-2xl tracking-[-0.02em]">{rupees(amount)}</span></p>;
}
