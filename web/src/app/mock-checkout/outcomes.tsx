"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Notice } from "@/components/ui/status";
import { send } from "@/lib/api";

const outcomes = [["paid", "Pay successfully"], ["failed", "Make the payment fail"], ["cancelled", "Cancel"]] as const;

export function Outcomes({ token, invoice }: { token: string; invoice: string }) {
  const router = useRouter();
  const [chosen, setChosen] = useState("");
  const [error, setError] = useState("");
  async function choose(outcome: string) {
    setChosen(outcome);
    setError("");
    try {
      await send("POST", "/mock-checkout", { token, outcome });
      router.replace(`/invoices/${invoice}?payment=${outcome}`);
    } catch (e) {
      setError((e as Error).message);
      setChosen("");
    }
  }
  return (
    <div className="grid gap-3">
      {outcomes.map(([outcome, name], i) => <Button key={outcome} size="lg" variant={i ? "outline" : "default"} pending={chosen === outcome} disabled={chosen !== ""} onClick={() => choose(outcome)}>{name}</Button>)}
      {error && <Notice tone="bad">{error}</Notice>}
    </div>
  );
}
