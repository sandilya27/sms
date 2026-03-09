"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Notice } from "@/components/ui/status";
import { type Schemas, send } from "@/lib/api";

/** The class teacher's line on each report card. */
export function RemarksForm({ path, students, closed }: { path: string; students: Schemas["ResultStudent"][]; closed: boolean }) {
  const router = useRouter();
  const [text, setText] = useState(() => Object.fromEntries(students.map((s) => [s.id, s.remark])));
  const [state, setState] = useState<"ready" | "saving" | "saved">("ready");
  const [error, setError] = useState("");

  async function save(e: React.FormEvent) {
    e.preventDefault();
    setState("saving");
    setError("");
    try {
      await send("PUT", path, { remarks: students.filter((s) => text[s.id] !== s.remark).map((s) => ({ id: s.id, text: text[s.id] })) });
      setState("saved");
      router.refresh();
    } catch (e) {
      setError((e as Error).message);
      setState("ready");
    }
  }
  return (
    <form method="post" onSubmit={save} className="max-w-4xl">
      <h2 className="text-lg font-semibold">Class teacher&apos;s remarks</h2>
      <p className="mt-1 mb-4 text-ink-soft">{closed ? "Printed on each report card." : "Printed on each report card. Leave one empty if you have nothing to add."}</p>
      <ul className="rounded-lg border bg-paper">
        {students.map((s) => (
          <li key={s.id} className="grid gap-x-4 gap-y-1.5 border-b border-rule px-5 py-3 last:border-0 sm:grid-cols-[12rem_minmax(0,1fr)] sm:items-center">
            <label htmlFor={`remark-${s.id}`} className="font-medium">{s.name}</label>
            {closed ? <p id={`remark-${s.id}`} className="text-ink-soft">{s.remark || "No remark"}</p>
              : <Input id={`remark-${s.id}`} maxLength={300} value={text[s.id]} onChange={(e) => { setText({ ...text, [s.id]: e.target.value }); setState("ready"); }} />}
          </li>
        ))}
      </ul>
      {!closed && (
        <div className="mt-4 flex flex-wrap items-center gap-4">
          <Button type="submit" size="lg" pending={state === "saving"}>Save remarks</Button>
          {state === "saved" && <span role="status" className="font-semibold text-good">Saved.</span>}
          {error && <Notice tone="bad" className="w-full">{error}</Notice>}
        </div>
      )}
    </form>
  );
}
