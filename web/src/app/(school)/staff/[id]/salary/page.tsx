import type { Metadata } from "next";
import Link from "next/link";
import { SalaryForm } from "@/components/pay-lines";
import { PayTable, TakeHome } from "@/components/payroll";
import { Empty, PageHeader, Panel } from "@/components/ui/page";
import type { Schemas } from "@/lib/api";
import { addMonths, rupees, showMonth, today } from "@/lib/format";
import { getSchool, read } from "@/lib/server";
import { PayslipList } from "../../../payslips/list";

export const metadata: Metadata = { title: "Salary" };

const net = (s: Schemas["Salary"]) => s.lines.reduce((n, l) => n + (l.kind === "earning" ? l.amount : -l.amount), 0);

export default async function Page({ params }: PageProps<"/staff/[id]/salary">) {
  const { id } = await params;
  const { can } = await getSchool();
  const [e, all, slips] = await Promise.all([
    read<Schemas["Employee"]>(`/employees/${id}`), read<Schemas["Salary"][]>(`/employees/${id}/salary`), read<Schemas["PayslipSummary"][]>(`/payslips?employeeId=${id}`),
  ]);
  const now = today().slice(0, 7), current = all.find((s) => s.since <= now), manage = can("payroll:manage") && !e.leftOn;
  const first = e.joinedOn.slice(0, 7), months = Array.from({ length: 16 }, (_, i) => addMonths(now, 3 - i)).filter((m) => m >= first);
  if (months.length === 0) months.push(first);
  return (
    <>
      <PageHeader title={`${e.name}'s salary`}><Link href={`/staff/${id}`} className="underline">{e.name}</Link>, {e.jobTitle || (e.kind === "teacher" ? "teacher" : "staff")}, joined in {showMonth(first)}.</PageHeader>
      <div className="grid items-start gap-5 xl:grid-cols-[minmax(0,1fr)_28rem]">
        <div className="grid min-w-0 gap-5">
          {current ? (
            <Panel title="Now" note={`A full month, since ${showMonth(current.since)}.`}><PayTable lines={current.lines} /><TakeHome amount={net(current)} /></Panel>
          ) : <Empty title="No salary set">{e.name} is left out of payroll until you set one.</Empty>}
          {all.length > 1 && (
            <Panel title="Every salary" flush>
              <ul className="divide-y">{all.map((s) => <li key={s.since} className="flex justify-between gap-4 px-5 py-3"><span>From {showMonth(s.since)}{s.since > now && <span className="text-ink-soft">, not started</span>}</span><span className="font-semibold">{rupees(net(s))}</span></li>)}</ul>
            </Panel>
          )}
          <section><h2 className="mb-3 text-lg font-semibold">Payslips</h2><PayslipList slips={slips} /></section>
        </div>
        {manage && (
          <Panel title={current ? "Change the salary" : "Set the salary"} note="Type provident fund, ESI, professional tax and TDS as deductions. The app doesn't work them out." className={current ? undefined : "max-xl:row-start-1"}>
            <SalaryForm key={all[0]?.since} employee={id} current={current?.lines ?? []} months={months.map((m) => ({ value: m, label: showMonth(m) }))} since={months.includes(now) ? now : months[months.length - 1]} />
          </Panel>
        )}
      </div>
    </>
  );
}
