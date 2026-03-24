"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { send } from "@/lib/api";

/** One click that changes something. Pass `confirm` when it can't be undone easily. */
export function ActionButton({ method, path, body, confirm, done, danger, goTo, children }: {
  method: "POST" | "PUT" | "DELETE";
  path: string;
  body?: unknown;
  /** Asks this question first. */
  confirm?: string;
  done?: string;
  danger?: boolean;
  /** Page to open afterwards, when this one is gone. */
  goTo?: string;
  children: string;
}) {
  const router = useRouter();
  const [state, setState] = useState<"ready" | "asking" | "sending" | "done">("ready");
  const [error, setError] = useState("");

  async function run() {
    setState("sending");
    setError("");
    try {
      await send(method, path, body);
      setState("done");
      if (goTo) router.push(goTo);
      router.refresh();
    } catch (e) {
      setError((e as Error).message);
      setState("ready");
    }
  }
  if (state === "asking") {
    return (
      <span className="inline-flex flex-wrap items-center gap-2" role="group" aria-label={confirm}>
        <span className="font-medium">{confirm}</span>
        <Button size="sm" variant={danger ? "destructive" : "default"} onClick={run} autoFocus>{children}</Button>
        <Button size="sm" variant="ghost" onClick={() => setState("ready")}>Cancel</Button>
      </span>
    );
  }
  return (
    <span className="inline-flex flex-wrap items-center gap-2">
      <Button size="sm" variant="outline" pending={state === "sending"} onClick={confirm ? () => setState("asking") : run}>{children}</Button>
      {error && <span role="alert" className="max-w-[40ch] text-xs font-medium text-bad">{error}</span>}
      {state === "done" && done && <span role="status" className="text-xs font-medium text-good">{done}</span>}
    </span>
  );
}
