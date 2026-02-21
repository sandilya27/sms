import type { Metadata } from "next";
import Link from "next/link";
import { ActionButton } from "@/components/action-button";
import { LocalTime } from "@/components/local-time";
import { Empty, PageHeader } from "@/components/ui/page";
import { Tag } from "@/components/ui/status";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { roleNames } from "@/lib/roles";
import { getSchool, read } from "@/lib/server";

export const metadata: Metadata = { title: "Accounts" };

export default async function Page() {
  const { can } = await getSchool();
  const manage = can("roles:manage");
  const [members, invitations] = await Promise.all([read<Schemas["Member"][]>("/members"), read<Schemas["Invitation"][]>("/invitations")]);
  return (
    <>
      <PageHeader title="Accounts">Everyone who can sign in to this school. To invite someone, open their page under <Link href="/staff" className="text-ink underline">Staff</Link> or their child&apos;s page under <Link href="/students" className="text-ink underline">Students</Link>.</PageHeader>
      <Table label="Accounts">
        <TableHeader><tr><TableHead>Name</TableHead><TableHead>Email</TableHead><TableHead>Role</TableHead>{manage && <TableHead><span className="sr-only">Action</span></TableHead>}</tr></TableHeader>
        <TableBody>
          {members.map((m) => (
            <TableRow key={m.id}>
              <TableCell className="font-semibold">{m.name}{m.isMe && <span className="font-normal text-ink-soft"> (you)</span>}</TableCell>
              <TableCell>{m.email}</TableCell>
              <TableCell>{roleNames([m.role])}</TableCell>
              {manage && <TableCell><ActionButton method="DELETE" path={`/members/${m.id}`} confirm={m.isMe ? "Remove your own access?" : `Stop ${m.name} signing in as ${roleNames([m.role])}?`} danger>Remove</ActionButton></TableCell>}
            </TableRow>
          ))}
        </TableBody>
      </Table>
      <h2 className="mt-12 mb-3 text-lg font-semibold">Waiting for a reply</h2>
      {invitations.length === 0 ? (
        <Empty title="No open invitations">Invitations stay here until they are accepted or withdrawn.</Empty>
      ) : (
        <Table label="Open invitations">
          <TableHeader><tr><TableHead>Email</TableHead><TableHead>Role</TableHead><TableHead>Invited</TableHead><TableHead>Status</TableHead>{manage && <TableHead><span className="sr-only">Action</span></TableHead>}</tr></TableHeader>
          <TableBody>
            {invitations.map((i) => (
              <TableRow key={i.id}>
                <TableCell className="font-semibold">{i.email}</TableCell>
                <TableCell>{roleNames([i.role])}</TableCell>
                <TableCell className="whitespace-nowrap"><LocalTime value={i.createdAt} /></TableCell>
                <TableCell>{i.expired ? <Tag tone="warn">Expired</Tag> : <Tag tone="note">Open</Tag>}</TableCell>
                {manage && <TableCell><ActionButton method="DELETE" path={`/invitations/${i.id}`} confirm="Withdraw it?" danger>Withdraw</ActionButton></TableCell>}
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </>
  );
}
