"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { Notice } from "@/components/ui/status";
import { send } from "@/lib/api";

/** Opens the payment page. The API decides the amount. */
export function PayOnline({ invoice, children }: { invoice: string; children: string }) {
  const [pending, setPending] = useState(false);
  const [error, setError] = useState("");
  return (
    <div className="grid justify-items-start gap-3">
      <Button size="lg" pending={pending} onClick={async () => {
        setPending(true);
        setError("");
        try {
          window.location.assign((await send<{ url: string }>("POST", `/invoices/${invoice}/checkout`)).url);
        } catch (e) {
          setError((e as Error).message);
          setPending(false);
        }
      }}>{children}</Button>
      {error && <Notice tone="bad">{error}</Notice>}
    </div>
  );
}

/** Shown on the way back from the gateway. Only the gateway's own message to us counts as paid, and it can take a moment. */
export function WaitForPayment() {
  const router = useRouter();
  const [checks, setChecks] = useState(0);
  const waiting = checks < 15;
  useEffect(() => {
    if (!waiting) return;
    const t = setTimeout(() => { router.refresh(); setChecks(checks + 1); }, 4000);
    return () => clearTimeout(t);
  }, [router, checks, waiting]);
  return (
    <Notice tone="note" className="mb-5">
      {waiting ? "If you paid, we are waiting for the bank to confirm it. This page updates by itself." : "The payment isn't confirmed yet. If money left your account, it will appear here within the hour, so please don't pay again."}
    </Notice>
  );
}
