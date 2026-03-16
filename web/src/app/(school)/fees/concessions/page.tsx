import type { Metadata } from "next";
import Link from "next/link";
import { ActionButton } from "@/components/action-button";
import { FeeTabs } from "@/components/fees";
import { LocalTime } from "@/components/local-time";
import { Empty, PageHeader } from "@/components/ui/page";
import type { Schemas } from "@/lib/api";
import { className, rupees } from "@/lib/format";
import { getSchool, read } from "@/lib/server";

export const metadata: Metadata = { title: "Concessions" };

export default async function Page() {
  const { can } = await getSchool();
  const waiting = await read<Schemas["PendingWaiver"][]>("/waivers");
  return (
    <>
      <PageHeader title="Concessions">Money the school agrees not to collect. A school admin decides, and never on their own request or for their own child.</PageHeader>
      <FeeTabs current="/fees/concessions" />
      {waiting.length === 0 ? <Empty title="Nothing is waiting for a decision">To ask for a concession, open the student&apos;s invoice.</Empty> : (
        <ul className="divide-y rounded-lg border bg-paper">
          {waiting.map((w) => (
            <li key={w.id} className="flex flex-wrap items-start justify-between gap-x-8 gap-y-3 px-5 py-4">
              <div className="min-w-0 flex-1 basis-72">
                <p><Link href={`/invoices/${w.invoiceId}`} className="link">{w.student}</Link><span className="text-ink-soft">{w.section && `, ${className(w.section)}`}</span></p>
                <p className="mt-1 max-w-[65ch] break-words">{w.reason}</p>
                <p className="mt-1 text-xs text-ink-soft">{w.requestedBy ? `Asked by ${w.requestedBy}, ` : ""}<LocalTime value={w.createdAt} /></p>
              </div>
              <div className="sm:text-right">
                <p className="text-lg font-semibold">{rupees(w.amount)}</p>
                <p className="text-ink-soft">of {rupees(w.balance)} left on {w.title}</p>
                {w.yours ? (
                  <div className="mt-3 flex flex-wrap gap-2 sm:justify-end">
                    <ActionButton method="POST" path={`/waivers/${w.id}/decision`} body={{ approve: true }} confirm={`Give ${rupees(w.amount)} off?`}>Approve</ActionButton>
                    <ActionButton method="POST" path={`/waivers/${w.id}/decision`} body={{ approve: false }} confirm="Turn it down?" danger>Turn down</ActionButton>
                  </div>
                ) : <p className="mt-2 text-xs text-ink-soft">{can("fees:approve") ? "Another school admin must decide this one" : "Waiting for a school admin"}</p>}
              </div>
            </li>
          ))}
        </ul>
      )}
    </>
  );
}
