"use client";

import { useState } from "react";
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
