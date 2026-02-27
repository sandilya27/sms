import type { Metadata } from "next";
import Link from "next/link";
import { ActionButton } from "@/components/action-button";
import { SendForm, TextField } from "@/components/send-form";
import { PageHeader } from "@/components/ui/page";
import type { Schemas } from "@/lib/api";
import { showTime } from "@/lib/format";
import { read } from "@/lib/server";

export const metadata: Metadata = { title: "Periods" };

function PeriodFields({ p }: { p?: Schemas["Period"] }) {
  return (
    <>
      <TextField name="name" label="Name" required maxLength={30} defaultValue={p?.name} />
      <TextField name="startsAt" label="Starts at" type="time" required defaultValue={p?.startsAt} />
      <TextField name="endsAt" label="Ends at" type="time" required defaultValue={p?.endsAt} />
    </>
  );
}

export default async function Page() {
  const periods = await read<Schemas["Period"][]>("/periods");
  return (
    <>
      <PageHeader title="Periods">The same times apply to every <Link href="/timetable" className="underline">timetable</Link>. Leave gaps for breaks.</PageHeader>
      <div className="grid gap-12 xl:grid-cols-[minmax(0,1fr)_20rem]">
        <section>
          <h2 className="border-b-2 border-ink pb-2 text-lg font-semibold">School day</h2>
          {periods.length === 0 && <p className="border-b border-rule py-3 text-ink-soft">No periods yet. Add the first one.</p>}
          <ul>
            {periods.map((p) => (
              <li key={p.id} className="border-b border-rule py-2">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <span><span className="font-semibold">{p.name}</span> <span className="text-ink-soft">{showTime(p.startsAt)} to {showTime(p.endsAt)}</span></span>
                  <ActionButton method="DELETE" path={`/periods/${p.id}`} confirm={`Remove ${p.name}?`} danger>Remove</ActionButton>
                </div>
                <details><summary className="w-fit cursor-pointer underline">Edit</summary>
                  <SendForm key={p.name + p.startsAt + p.endsAt} method="PUT" path={`/periods/${p.id}`} submit="Save period" className="my-4 grid max-w-sm gap-4"><PeriodFields p={p} /></SendForm>
                </details>
              </li>
            ))}
          </ul>
        </section>
        <section>
          <h2 className="mb-4 text-lg font-semibold">Add a period</h2>
          <SendForm path="/periods" submit="Add period"><PeriodFields /></SendForm>
        </section>
      </div>
    </>
  );
}
