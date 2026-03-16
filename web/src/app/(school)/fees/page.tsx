import type { Metadata } from "next";
import Link from "next/link";
import { FeeTabs, Progress } from "@/components/fees";
import { SelectField, SendForm, TextField } from "@/components/send-form";
import { Empty, PageHeader, Panel } from "@/components/ui/page";
import { Tag } from "@/components/ui/status";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { YearTabs } from "@/components/year-tabs";
import type { Schemas } from "@/lib/api";
import { currentYear, rupees, showDate } from "@/lib/format";
import { getSchool, read } from "@/lib/server";
import { cn } from "@/lib/utils";

export const metadata: Metadata = { title: "Fees" };

export default async function Page({ searchParams }: PageProps<"/fees">) {
  const { can } = await getSchool();
  const manage = can("fees:manage");
  const years = await read<Schemas["AcademicYear"][]>("/academic-years");
  const wanted = (await searchParams).year;
  const year = years.find((y) => y.id === wanted) ?? currentYear(years);
  if (!year) return <><PageHeader title="Fees" /><Empty title="Start with an academic year">Fees belong to a year. <Link href="/academic-years" className="link">Add the current year</Link> first.</Empty></>;
  const fees = await read<Schemas["FeeRow"][]>(`/academic-years/${year.id}/fees`);
  const sum = (key: "billed" | "waived" | "collected" | "unpaid") => fees.reduce((n, f) => n + f[key], 0);
  const expected = sum("billed") - sum("waived");
  return (
    <>
      <PageHeader title="Fees">Set what each class pays, send the invoices, then record payments as they come in.</PageHeader>
      <FeeTabs current="/fees" />
      <YearTabs years={years} current={year.id} path="/fees" />
      <div className={cn("grid items-start gap-5", manage && "xl:grid-cols-[minmax(0,1fr)_20rem]")}>
        <div className="grid gap-5">
          {expected > 0 && (
            <section aria-label={`Collected in ${year.name}`} className="on-dark rounded-lg bg-school-deep p-5 text-white sm:p-6">
              <p className="text-school-light">Collected for {year.name}</p>
              <p className="mt-1 text-3xl font-semibold tracking-[-0.03em]">{rupees(sum("collected"))}</p>
              <Progress part={sum("collected")} whole={expected} className="mt-4 h-2 bg-white/20" />
              <dl className="mt-4 flex flex-wrap gap-x-10 gap-y-3">
                {[["Expected", expected], ["Still to come", sum("unpaid")], ["Concessions given", sum("waived")]].map(([name, n]) => (
                  <div key={name}><dt className="text-school-light">{name}</dt><dd className="text-lg font-semibold">{rupees(Number(n))}</dd></div>
                ))}
              </dl>
            </section>
          )}
          {fees.length === 0 ? (
            <Empty title={`No fees in ${year.name}`}>{manage ? "Add the first one, such as Quarter 1, with the form on this page." : "Fees appear here once the accounts office adds them."}</Empty>
          ) : (
            <Table label={`Fees in ${year.name}`}>
              <TableHeader><tr><TableHead>Fee</TableHead><TableHead numeric className="max-sm:hidden">Billed</TableHead><TableHead numeric>Collected</TableHead><TableHead numeric>Unpaid</TableHead></tr></TableHeader>
              <TableBody>
                {fees.map((f) => (
                  <TableRow key={f.id}>
                    <TableCell className="whitespace-nowrap"><Link href={`/fees/${f.id}`} className="link">{f.name}</Link><span className="block text-xs text-ink-soft">Due {showDate(f.dueOn)}</span></TableCell>
                    {f.issuedAt ? (
                      <>
                        <TableCell numeric className="max-sm:hidden">{rupees(f.billed)}<span className="block text-xs text-ink-soft">{f.invoices} {f.invoices === 1 ? "invoice" : "invoices"}</span></TableCell>
                        <TableCell numeric className="text-school"><span className="text-ink">{rupees(f.collected)}</span><Progress part={f.collected} whole={f.billed - f.waived} className="mt-2 ml-auto w-24" /></TableCell>
                        <TableCell numeric>{f.unpaid ? <Link href={`/fees/invoices?feeId=${f.id}&state=unpaid`} className="underline">{rupees(f.unpaid)}</Link> : rupees(0)}</TableCell>
                      </>
                    ) : <TableCell colSpan={3} className="text-right"><Tag tone="warn">Not sent yet</Tag></TableCell>}
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </div>
        {manage && (
          <Panel title="Add a fee">
            <SendForm key={year.id} path="/fees" extra={{ yearId: year.id }} optional={["copyFrom"]} submit="Add fee" goTo="/fees/:id">
              <TextField name="name" label="Name" hint="Families see this. For example, Quarter 1" required maxLength={60} />
              <TextField name="dueOn" label="Due date" type="date" required />
              {fees.length > 0 && <SelectField name="copyFrom" label="Copy amounts from" empty="Start empty" options={fees.map((f) => ({ value: f.id, label: f.name }))} />}
            </SendForm>
          </Panel>
        )}
      </div>
    </>
  );
}
