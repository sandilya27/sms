import { ActionButton } from "@/components/action-button";
import { SendForm, TextField } from "@/components/send-form";
import { Panel } from "@/components/ui/page";
import { Notice, Tag } from "@/components/ui/status";
import type { Schemas } from "@/lib/api";
import { read } from "@/lib/server";

/** Connects the school's own Razorpay account, so fees paid online go straight to the school. */
export async function OnlinePayments() {
  const a = await read<Schemas["PaymentAccount"]>("/payment-account");
  if (a.gateway === "none") return null;
  if (a.gateway === "mock") {
    return <Panel className="mt-5 max-w-4xl" title="Online payments"><Notice tone="note">This is a practice server. Families see a pretend payment page, and no money moves.</Notice></Panel>;
  }
  return (
    <Panel
      className="mt-5 max-w-4xl" title="Online payments"
      note="Families pay into your school's own Razorpay account. The money never passes through us."
      actions={a.connected && <span className="flex flex-wrap items-center gap-3">
        <Tag tone={a.enabled ? "good" : "note"}>{a.enabled ? "On" : "Off"}</Tag>
        {a.enabled
          ? <ActionButton key="off" method="PUT" path="/payment-account/enabled" body={{ enabled: false }} confirm="Hide the pay button?">Turn off</ActionButton>
          : <ActionButton key="on" method="PUT" path="/payment-account/enabled" body={{ enabled: true }}>Turn on</ActionButton>}
      </span>}
    >
      {a.connected && a.keyId.startsWith("rzp_test_") && <Notice tone="warn" className="mb-5">Connected with a test key. Payments look real here, but no money moves.</Notice>}
      <div className="grid gap-x-10 gap-y-6 md:grid-cols-2">
        <div>
          <h3 className="font-semibold">In your Razorpay dashboard</h3>
          <ol className="mt-2 grid max-w-[60ch] list-decimal gap-2.5 pl-5 text-ink-soft">
            <li>Create an API key. Copy its ID and secret.</li>
            <li>Add a webhook with this address: <span className="mt-1 block rounded-sm bg-wash px-2 py-1.5 font-mono text-xs break-all text-ink select-all">{a.webhook}</span></li>
            <li>Make up a long webhook secret, and enter the same one there and here.</li>
            <li>Tick the events <span className="font-mono text-xs text-ink">payment_link.paid</span>, <span className="font-mono text-xs text-ink">payment_link.expired</span> and <span className="font-mono text-xs text-ink">payment_link.cancelled</span>.</li>
          </ol>
        </div>
        <SendForm key={a.keyId} method="PUT" keep={false} path="/payment-account" submit={a.connected ? "Replace the keys" : "Connect Razorpay"} done="Razorpay accepted the keys. They are saved, encrypted." className="grid content-start gap-4">
          <TextField name="keyId" label="Key ID" required maxLength={60} autoComplete="off" defaultValue={a.keyId} placeholder="rzp_live_" />
          <TextField name="keySecret" label="Key secret" hint={a.connected ? "For safety, the saved one is never shown" : undefined} type="password" required minLength={8} maxLength={100} autoComplete="new-password" />
          <TextField name="webhookSecret" label="Webhook secret" hint="At least 16 characters" type="password" required minLength={16} maxLength={100} autoComplete="new-password" />
        </SendForm>
      </div>
    </Panel>
  );
}
