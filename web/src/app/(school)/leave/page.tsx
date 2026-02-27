import type { Metadata } from "next";
import Link from "next/link";
import { ActionButton } from "@/components/action-button";
import { Pager } from "@/components/people-list";
import { SendForm, TextField } from "@/components/send-form";
import { buttonVariants } from "@/components/ui/button";
import { Empty, PageHeader } from "@/components/ui/page";
import { Tag, type Tone } from "@/components/ui/status";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { leaveKinds, showDate } from "@/lib/format";
import { getSchool, read } from "@/lib/server";

export const metadata: Metadata = { title: "Leave" };

type Leave = Schemas["LeaveRequest"];
const states: Record<Leave["status"], [Tone, string]> = {
  pending: ["warn", "Waiting"], approved: ["good", "Approved"], rejected: ["bad", "Turned down"], cancelled: ["note", "Cancelled"],
};
const kind = (l: Leave) => leaveKinds.find((k) => k.value === l.kind)?.label;
const dates = (l: Leave) => (l.fromDate === l.toDate ? showDate(l.fromDate) : `${showDate(l.fromDate)} to ${showDate(l.toDate)}`);

export default async function Page({ searchParams }: PageProps<"/leave">) {
  const page = String(Number((await searchParams).page) || 1);
  const { can, school } = await getSchool();
  const family = school.roles.every((r) => r === "parent" || r === "student");
  const [all, waiting, children] = await Promise.all([
    read<Schemas["LeavePage"]>(`/leave?page=${page}`),
    can("leave:decide") ? read<Schemas["LeavePage"]>("/leave?waiting=true") : null,
    family ? read<Schemas["StudentPage"]>("/students") : null,
  ]);
  return (
    <>
      <PageHeader title="Leave" actions={
        <div className="flex flex-wrap gap-2">
          {children ? children.students.map((s) => <Link key={s.id} href={`/leave/new?student=${s.id}`} className={buttonVariants()}>Ask for {s.name}</Link>) : <Link href="/leave/new" className={buttonVariants()}>Ask for leave</Link>}
        </div>
      }>
        {can("leave:decide") ? "To record leave for someone else, open their page." : undefined}
      </PageHeader>
      {waiting && waiting.total > 0 && (
        <section className="mb-12 max-w-3xl">
          <h2 className="border-b-2 border-ink pb-2 text-lg font-semibold">Waiting for you ({waiting.total})</h2>
          <ul>
            {waiting.leave.map((l) => (
              <li key={l.id} className="grid gap-3 border-b border-rule py-4">
                <div>
                  <p className="text-base font-semibold">{l.person}</p>
                  <p>{dates(l)}. {kind(l)}: {l.reason}</p>
                </div>
                <div className="flex flex-wrap items-start gap-4">
                  <ActionButton method="PUT" path={`/leave/${l.id}/decision`} body={{ status: "approved" }}>Approve</ActionButton>
                  <details>
                    <summary className="w-fit cursor-pointer py-1 underline">Turn down</summary>
                    <SendForm method="PUT" path={`/leave/${l.id}/decision`} extra={{ status: "rejected" }} submit="Turn down" className="mt-3 grid gap-3">
                      <TextField name="note" label="Reason" hint="They will see this" required maxLength={300} />
                    </SendForm>
                  </details>
                </div>
              </li>
            ))}
          </ul>
        </section>
      )}
      <h2 className="mb-3 text-lg font-semibold">All requests</h2>
      {all.total === 0 ? <Empty title="No leave yet">Requests appear here with what was decided.</Empty> : (
        <Table label="Leave requests">
          <TableHeader><tr><TableHead>Name</TableHead><TableHead>Dates</TableHead><TableHead>Reason</TableHead><TableHead>Decision</TableHead><TableHead><span className="sr-only">Cancel</span></TableHead></tr></TableHeader>
          <TableBody>
            {all.leave.map((l) => (
              <TableRow key={l.id}>
                <TableCell className="font-semibold">{l.person}</TableCell>
                <TableCell className="min-w-32">{dates(l)}</TableCell>
                <TableCell className="min-w-40"><span className="text-ink-soft">{kind(l)}.</span> {l.reason}</TableCell>
                <TableCell className="min-w-32"><Tag tone={states[l.status][0]}>{states[l.status][1]}</Tag>{l.decidedBy && <span className="block text-ink-soft">{l.decidedBy}</span>}{l.note && <span className="block">{l.note}</span>}</TableCell>
                <TableCell className="text-right">{l.canCancel && <ActionButton method="POST" path={`/leave/${l.id}/cancel`} confirm="Cancel this leave?" danger>Cancel leave</ActionButton>}</TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
      <Pager path="/leave" query={{ page }} total={all.total} />
    </>
  );
}
