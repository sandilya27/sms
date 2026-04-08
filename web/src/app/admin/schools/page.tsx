import type { Metadata } from "next";
import { ActionButton } from "@/components/action-button";
import { Crest } from "@/components/crest";
import { SendForm, TextField } from "@/components/send-form";
import { Empty, PageHeader } from "@/components/ui/page";
import { Tag } from "@/components/ui/status";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { read } from "@/lib/server";

export const metadata: Metadata = { title: "Schools" };

export default async function Page() {
  const schools = await read<Schemas["PlatformSchool"][]>("/platform/schools");
  return (
    <>
      <PageHeader title="Schools">Every school on the platform.</PageHeader>
      {schools.length === 0 ? (
        <Empty title="No schools yet">Schools appear here once you approve their applications.</Empty>
      ) : (
        <Table label="Schools">
          <TableHeader>
            <tr><TableHead>School</TableHead><TableHead>Code</TableHead><TableHead>City</TableHead><TableHead numeric>People</TableHead><TableHead>Status</TableHead><TableHead><span className="sr-only">Action</span></TableHead></tr>
          </TableHeader>
          <TableBody>
            {schools.map((s) => (
              <TableRow key={s.id}>
                <TableCell>
                  <span className="flex items-center gap-3 font-medium"><Crest name={s.name} colours={s.colours} logo={s.logo} className="size-9" />{s.name}</span>
                </TableCell>
                <TableCell className="font-mono">{s.code}</TableCell>
                <TableCell>{s.city}</TableCell>
                <TableCell numeric>{s.people}</TableCell>
                <TableCell><Tag tone={s.status === "active" ? "good" : "bad"}>{s.status === "active" ? "Active" : "Suspended"}</Tag></TableCell>
                <TableCell>
                  {s.status === "active" ? (
                    <ActionButton key="suspend" method="PUT" path={`/platform/schools/${s.id}/status`} body={{ status: "suspended" }} confirm="End everyone's access now?" danger>Suspend</ActionButton>
                  ) : (
                    <ActionButton key="reopen" method="PUT" path={`/platform/schools/${s.id}/status`} body={{ status: "active" }}>Reopen</ActionButton>
                  )}
                  {s.takeover && (
                    <div className="mt-2 grid max-w-60 justify-items-start gap-2">
                      <span><Tag tone="warn">Takeover waiting</Tag> <span className="block pt-1 text-xs break-words text-ink-soft">{s.takeover} has not accepted yet</span></span>
                      <ActionButton method="DELETE" path={`/platform/schools/${s.id}/takeover`} confirm="Withdraw it?" danger>Withdraw takeover</ActionButton>
                    </div>
                  )}
                  <details className="mt-1">
                    <summary className="disclose">Invite an admin</summary>
                    <SendForm path={`/platform/schools/${s.id}/admin-invitation`} submit="Send invitation" done="Invitation sent." className="mt-2 grid w-60 gap-3">
                      <TextField name="email" label="Email" type="email" required maxLength={254} />
                    </SendForm>
                  </details>
                  <details className="mt-1">
                    <summary className="disclose">Replace its admins</summary>
                    <p className="mt-2 max-w-60 text-xs text-ink-soft">For when the admins have gone or are in dispute. Once this person accepts, everyone else stops being a School Admin.</p>
                    <SendForm path={`/platform/schools/${s.id}/takeover`} submit="Send takeover" done="Sent." className="mt-2 grid w-60 gap-3">
                      <TextField name="email" label="New admin's email" type="email" required maxLength={254} />
                      <TextField name="reason" label="Reason" hint="Kept in the school's audit log" required maxLength={300} />
                    </SendForm>
                  </details>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </>
  );
}
