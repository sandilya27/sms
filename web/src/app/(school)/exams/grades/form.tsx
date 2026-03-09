"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Field } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Notice } from "@/components/ui/status";
import { ApiError, type Schemas, send } from "@/lib/api";

export function GradesForm({ scale }: { scale: Schemas["Scale"] }) {
  const router = useRouter();
  const [bands, setBands] = useState(() => scale.bands.map((b, i) => ({ key: i, name: b.name, from: String(b.from) })));
  const [pass, setPass] = useState(String(scale.passPercent));
  const [state, setState] = useState<"ready" | "saving" | "saved">("ready");
  const [error, setError] = useState<ApiError | null>(null);
  const change = (next: typeof bands) => { setBands(next); setState("ready"); };

  async function save(e: React.FormEvent) {
    e.preventDefault();
    setState("saving");
    setError(null);
    try {
      await send("PUT", "/grade-scale", { passPercent: Number(pass), bands: bands.map((b) => ({ name: b.name, from: Number(b.from) })) });
      setState("saved");
      router.refresh();
    } catch (e) {
      setError(e as ApiError);
      setState("ready");
    }
  }
  return (
    <form method="post" onSubmit={save} className="grid gap-5">
      <fieldset>
        <legend className="mb-3 font-medium">Grades, best first</legend>
        <ul className="grid gap-2">
          {bands.map((b, i) => {
            const bad = error?.fields[`bands[${i}].name`] ?? error?.fields[`bands[${i}].from`];
            const set = (part: Partial<typeof b>) => change(bands.map((x) => (x === b ? { ...x, ...part } : x)));
            return (
              <li key={b.key} className="grid grid-cols-[4rem_auto_4.5rem_auto_1fr] items-center gap-2 sm:grid-cols-[5rem_auto_5.5rem_auto_1fr] sm:gap-3">
                <Input aria-label={`Grade ${i + 1}`} value={b.name} required maxLength={6} onChange={(e) => set({ name: e.target.value })} />
                <span className="text-ink-soft">from</span>
                <Input aria-label={`Lowest percentage for grade ${i + 1}`} type="number" min={0} max={100} step="any" required value={b.from} disabled={i === bands.length - 1} onChange={(e) => set({ from: e.target.value })} className="text-right" />
                <span className="text-ink-soft">%</span>
                {bands.length > 1 && i < bands.length - 1 && <Button type="button" variant="ghost" size="sm" className="justify-self-start" aria-label={`Remove grade ${b.name || i + 1}`} onClick={() => change(bands.filter((x) => x !== b))}>Remove</Button>}
                {bad && <p role="alert" className="col-span-full text-xs font-medium text-bad">{bad}</p>}
              </li>
            );
          })}
        </ul>
        {bands.length < 15 && <Button type="button" variant="outline" size="sm" className="mt-3" onClick={() => change([...bands.slice(0, -1), { key: Math.max(...bands.map((b) => b.key)) + 1, name: "", from: "" }, bands[bands.length - 1]])}>Add a grade</Button>}
      </fieldset>
      <div className="max-w-48"><Field label="Pass mark, in percent" hint="Needed in every subject" error={error?.fields.passPercent}><Input type="number" min={0} max={100} required value={pass} onChange={(e) => { setPass(e.target.value); setState("ready"); }} /></Field></div>
      <div className="flex flex-wrap items-center gap-4">
        <Button type="submit" pending={state === "saving"}>Save grades</Button>
        {state === "saved" && <span role="status" className="font-semibold text-good">Saved.</span>}
        {error && <Notice tone="bad" className="w-full">{error.message}</Notice>}
      </div>
    </form>
  );
}
