import type { Metadata } from "next";
import Link from "next/link";
import { ActionButton } from "@/components/action-button";
import { SendForm, TextField } from "@/components/send-form";
import { buttonVariants } from "@/components/ui/button";
import { Empty, PageHeader, Panel } from "@/components/ui/page";
import { Notice, Tag } from "@/components/ui/status";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { className, rupees, showDate } from "@/lib/format";
import { getSchool, read } from "@/lib/server";
import { cn } from "@/lib/utils";

export const metadata: Metadata = { title: "Fee" };

export default async function Page({ params }: PageProps<"/fees/[id]">) {
  const { id } = await params;
  const { can } = await getSchool();
  const manage = can("fees:manage");
  const [fee, classes] = await Promise.all([read<Schemas["Fee"]>(`/fees/${id}`), read<Schemas["Named"][]>("/classes")]);
  const students = `${fee.waiting} ${fee.waiting === 1 ? "student" : "students"}`;
  return (
    <>
      <PageHeader title={fee.name} actions={fee.issuedAt && <Link href={`/fees/invoices?feeId=${id}`} className={buttonVariants({ variant: "outline" })}>See its invoices</Link>}>
        <Link href={`/fees?year=${fee.yearId}`} className="underline">{fee.year}</Link>{`. Due on ${showDate(fee.dueOn)}.`}
      </PageHeader>
      {fee.issuedAt && fee.waiting > 0 && <Notice tone="warn" className="mb-5">{`${students} joined after the invoices were sent and ${fee.waiting === 1 ? "has" : "have"} none yet.`}</Notice>}
      <div className={cn("grid items-start gap-5", manage && "xl:grid-cols-[minmax(0,1fr)_22rem]")}>
        {classes.length === 0 ? <Empty title="Add classes first">Each class has its own amounts. <Link href="/classes" className="link">Add classes</Link>, then come back.</Empty> : (
          <Table label="Amounts for each class">
            <TableHeader><tr><TableHead>Class</TableHead><TableHead className="max-sm:hidden">What it is for</TableHead><TableHead numeric>Each student pays</TableHead></tr></TableHeader>
            <TableBody>
              {classes.map((c) => {
                const lines = fee.classes.find((x) => x.classId === c.id)?.lines ?? [];
                return (
                  <TableRow key={c.id}>
                    <TableCell className="font-medium">{className(c.name)}</TableCell>
                    <TableCell className="text-ink-soft max-sm:hidden">{lines.map((l) => `${l.name} ${rupees(l.amount)}`).join(", ") || "Nothing set"}</TableCell>
                    <TableCell numeric>
                      <span className="font-semibold">{lines.length > 0 && rupees(lines.reduce((n, l) => n + l.amount, 0))}</span>
                      {manage && !fee.issuedAt && <Link href={`/fees/${id}/amounts?class=${c.id}`} aria-label={`${lines.length ? "Change" : "Set"} amounts for ${className(c.name)}`} className="ml-4 link">{lines.length ? "Change" : "Set amounts"}</Link>}
                    </TableCell>
                  </TableRow>
                );
              })}
            </TableBody>
          </Table>
        )}
        {manage && (
          <div className="grid gap-5">
            <Panel title="Invoices" note={fee.issuedAt ? undefined : "Check the amounts first. They close once invoices are sent."}>
              <div className="grid justify-items-start gap-3">
                {fee.issuedAt && fee.waiting === 0 && <Tag tone="good">{`Sent on ${showDate(fee.issuedAt.slice(0, 10))}`}</Tag>}
                {fee.waiting > 0 && <ActionButton method="POST" path={`/fees/${id}/issue`} confirm={`Send invoices for ${students} and tell their families?`}>{`Send ${fee.waiting} ${fee.waiting === 1 ? "invoice" : "invoices"}`}</ActionButton>}
                {!fee.issuedAt && fee.waiting === 0 && <p className="text-ink-soft">Set amounts for a class that has students, and you can send them from here.</p>}
              </div>
            </Panel>
            <Panel title="Name and due date" note={fee.issuedAt ? "Changes reach the invoices already sent." : undefined}>
              <SendForm method="PUT" path={`/fees/${id}`} submit="Save" done="Saved.">
                <TextField name="name" label="Name" required maxLength={60} defaultValue={fee.name} />
                <TextField name="dueOn" label="Due date" type="date" required defaultValue={fee.dueOn} />
              </SendForm>
            </Panel>
            {fee.issuedAt && (
              <Panel title="Sent with a mistake?">
                <details>
                  <summary className="disclose">Withdraw every invoice</summary>
                  <p className="mt-3 text-ink-soft">This voids them all and opens the amounts again. It only works while nobody has paid.</p>
                  <SendForm path={`/fees/${id}/withdraw`} submit="Withdraw invoices" className="mt-4 grid gap-4"><TextField name="reason" label="Reason" required maxLength={200} /></SendForm>
                </details>
              </Panel>
            )}
          </div>
        )}
      </div>
    </>
  );
}
