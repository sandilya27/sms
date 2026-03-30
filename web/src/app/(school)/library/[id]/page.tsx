import type { Metadata } from "next";
import { ActionButton } from "@/components/action-button";
import { AddCopies, BookFields } from "@/components/library";
import { Details } from "@/components/people-list";
import { SendForm } from "@/components/send-form";
import { Empty, PageHeader, Panel } from "@/components/ui/page";
import { Tag } from "@/components/ui/status";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { showDate, today } from "@/lib/format";
import { getSchool, read } from "@/lib/server";

export const metadata: Metadata = { title: "Book" };

function State({ copy }: { copy: Schemas["Copy"] }) {
  if (copy.state !== "in_use") return <Tag tone={copy.state === "lost" ? "bad" : "note"}>{copy.state === "lost" ? "Lost" : "Withdrawn"}</Tag>;
  if (!copy.lent) return <Tag tone="good">On the shelf</Tag>;
  return (
    <>
      <Tag tone={copy.dueOn < today() ? "bad" : "warn"}>{copy.dueOn < today() ? "Overdue" : "Lent"}</Tag>
      <span className="mt-1 block text-ink-soft">{copy.borrower && <><span className="font-medium text-ink">{copy.borrower}</span>, </>}due {showDate(copy.dueOn)}</span>
    </>
  );
}

export default async function Page({ params }: PageProps<"/library/[id]">) {
  const { id } = await params;
  const { can } = await getSchool();
  const manage = can("library:manage");
  const b = await read<Schemas["Book"]>(`/books/${id}`);
  const set = (c: Schemas["Copy"], state: string, name: string, confirm?: string) => <ActionButton key={state} method="PUT" path={`/book-copies/${c.id}`} body={{ state }} confirm={confirm} danger={Boolean(confirm)}>{name}</ActionButton>;
  const copies = b.copies.length === 0 ? <Empty title="No copies">Add the copies the school has, so they can be lent.</Empty> : (
    <Table label="Copies">
      <TableHeader><tr><TableHead>Number</TableHead><TableHead>Where it is</TableHead>{manage && <TableHead><span className="sr-only">Actions</span></TableHead>}</tr></TableHeader>
      <TableBody>
        {b.copies.map((c) => (
          <TableRow key={c.id}>
            <TableCell className="font-medium whitespace-nowrap">{c.number}</TableCell>
            <TableCell><State copy={c} /></TableCell>
            {manage && (
              <TableCell><span key={c.state + c.lent} className="flex flex-wrap justify-end gap-2">
                {c.state !== "in_use" ? set(c, "in_use", "Back in use") : (
                  <>{set(c, "lost", "Mark as lost", c.lent ? `Lost by ${c.borrower}?` : "Lost?")}{!c.lent && set(c, "withdrawn", "Withdraw", "Take it out of use?")}</>
                )}
              </span></TableCell>
            )}
          </TableRow>
        ))}
      </TableBody>
    </Table>
  );
  return (
    <>
      <PageHeader title={b.title}>{b.author}</PageHeader>
      <div className="grid items-start gap-5 xl:grid-cols-[minmax(0,1fr)_24rem]">
        <div className="min-w-0">{copies}</div>
        {manage ? (
          <div className="grid gap-5">
            <Panel title="Add copies"><AddCopies book={id} /></Panel>
            <Panel title="Details">
              <SendForm method="PUT" path={`/books/${id}`} submit="Save details" done="Saved." className="grid gap-4"><BookFields book={b} /></SendForm>
              <p className="mt-6 border-t pt-4"><ActionButton method="DELETE" path={`/books/${id}`} confirm="Remove this book and its copies?" danger goTo="/library">Remove book</ActionButton></p>
            </Panel>
          </div>
        ) : <Details items={[["Category", b.category], ["Shelf", b.shelf], ["ISBN", b.isbn]]} />}
      </div>
    </>
  );
}
