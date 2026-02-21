import type { Metadata } from "next";
import { LocalTime } from "@/components/local-time";
import { SendForm, TextField } from "@/components/send-form";
import { Empty, PageHeader } from "@/components/ui/page";
import { Tag } from "@/components/ui/status";
import type { Schemas } from "@/lib/api";
import { showPhone } from "@/lib/format";
import { read } from "@/lib/server";

export const metadata: Metadata = { title: "Applications" };

const codeFor = (name: string) => name.toLowerCase().replace(/[^a-z0-9]+/g, "-").replace(/^-|-$/g, "").slice(0, 30).replace(/-$/, "");

export default async function Page() {
  const all = await read<Schemas["Application"][]>("/platform/applications");
  const waiting = all.filter((a) => a.status === "pending"), decided = all.filter((a) => a.status !== "pending");
  return (
    <>
      <PageHeader title="Applications">Approving one opens the school and emails its first admin an invitation.</PageHeader>
      {waiting.length === 0 && <Empty title="Nothing to review">Schools apply at /apply, and new applications appear here.</Empty>}
      <ul>
        {waiting.map((a) => (
          <li key={a.id} className="grid gap-6 border-t-2 border-ink py-6 lg:grid-cols-[minmax(0,1fr)_18rem]">
            <div>
              <h2 className="text-lg font-semibold">{a.schoolName}</h2>
              <p className="text-ink-soft">{a.city}, {a.state}. Applied <LocalTime value={a.createdAt} /></p>
              <p className="mt-3 font-medium">{a.contactName}</p>
              <p><a href={`mailto:${a.email}`} className="break-all underline">{a.email}</a></p>
              <p><a href={`tel:${a.phone}`} className="underline">{showPhone(a.phone)}</a></p>
            </div>
            <div className="grid content-start gap-4">
              <SendForm path={`/platform/applications/${a.id}/approve`} submit="Approve and invite" className="grid gap-3">
                <TextField name="code" label="School code" hint="Short and permanent" required pattern="[a-z0-9\-]{2,30}" title="Small letters, numbers and hyphens" defaultValue={codeFor(a.schoolName)} />
              </SendForm>
              <details>
                <summary className="w-fit cursor-pointer underline">Turn down</summary>
                <SendForm path={`/platform/applications/${a.id}/reject`} submit="Turn down" className="mt-3 grid gap-3">
                  <TextField name="reason" label="Reason" hint="Kept in our records. The school is not emailed." required maxLength={300} />
                </SendForm>
              </details>
            </div>
          </li>
        ))}
      </ul>
      {decided.length > 0 && (
        <section className="mt-12">
          <h2 className="border-b-2 border-ink pb-2 text-lg font-semibold">Already decided</h2>
          <ul>
            {decided.map((a) => (
              <li key={a.id} className="flex flex-wrap items-center gap-x-4 gap-y-1 border-b border-rule py-2.5">
                <span className="font-semibold">{a.schoolName}</span>
                <Tag tone={a.status === "approved" ? "good" : "bad"}>{a.status === "approved" ? "Approved" : "Turned down"}</Tag>
                <span className="text-ink-soft">{a.reason}</span>
              </li>
            ))}
          </ul>
        </section>
      )}
    </>
  );
}
