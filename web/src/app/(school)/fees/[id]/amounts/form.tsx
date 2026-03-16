"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { moneyPattern } from "@/components/send-form";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Notice } from "@/components/ui/status";
import { type Schemas, send } from "@/lib/api";
import { className, plainRupees, rupees, toPaise } from "@/lib/format";

export function AmountsForm({ fee, current, classes }: { fee: Schemas["Fee"]; current: Schemas["Named"]; classes: Schemas["Named"][] }) {
  const router = useRouter();
  const [rows, setRows] = useState(() => {
    const lines = fee.classes.find((c) => c.classId === current.id)?.lines ?? [];
    return [...lines.map((l) => ({ name: l.name, amount: plainRupees(l.amount) })), ...(lines.length ? [] : [{ name: "Tuition", amount: "" }])];
  });
  const [also, setAlso] = useState<string[]>([]);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const total = rows.reduce((n, r) => n + (toPaise(r.amount) || 0), 0);
  const set = (at: number, change: Partial<(typeof rows)[number]>) => setRows(rows.map((r, i) => (i === at ? { ...r, ...change } : r)));

  async function save(e: React.FormEvent) {
    e.preventDefault();
    setSaving(true);
    setError("");
    try {
      await send("PUT", `/fees/${fee.id}/amounts`, { classIds: [current.id, ...also], lines: rows.map((r) => ({ name: r.name, amount: toPaise(r.amount) })) });
      router.push(`/fees/${fee.id}`);
      router.refresh();
    } catch (e) {
      setError((e as Error).message);
      setSaving(false);
    }
  }
  return (
    <form method="post" onSubmit={save} className="grid max-w-2xl gap-5">
      <div className="rounded-lg border bg-paper">
        <div aria-hidden className="hidden sm:grid grid-cols-[minmax(0,1fr)_8rem_4.5rem] gap-3 px-5 pt-4 text-xs text-ink-soft"><span>What it is for</span><span>Rupees</span></div>
        <ul>
          {rows.map((r, i) => (
            <li key={i} className="grid grid-cols-[minmax(0,1fr)_4.5rem] items-center gap-x-3 gap-y-2 px-5 py-2 max-sm:border-b max-sm:py-4 max-sm:last:border-0 sm:grid-cols-[minmax(0,1fr)_8rem_4.5rem] sm:first:pt-4">
              <Input aria-label={`Part ${i + 1}, what it is for`} value={r.name} onChange={(e) => set(i, { name: e.target.value })} required maxLength={60} className="max-sm:col-span-full" />
              <Input aria-label={`Part ${i + 1}, rupees`} value={r.amount} onChange={(e) => set(i, { amount: e.target.value })} required inputMode="decimal" pattern={moneyPattern} title="An amount in rupees, such as 12,500" className="text-right" />
              <Button type="button" variant="ghost" size="sm" aria-label={`Remove part ${i + 1}`} onClick={() => setRows(rows.filter((_, x) => x !== i))}>Remove</Button>
            </li>
          ))}
        </ul>
        <div className="mt-2 flex items-center justify-between gap-4 border-t px-5 py-3">
          <Button type="button" variant="outline" size="sm" disabled={rows.length >= 8} onClick={() => setRows([...rows, { name: "", amount: "" }])}>Add a part</Button>
          <p className="font-semibold"><span className="font-normal text-ink-soft">Total </span>{rupees(total)}</p>
        </div>
      </div>
      {classes.length > 1 && (
        <fieldset className="rounded-lg border bg-paper px-5 py-4">
          <legend className="sr-only">Other classes</legend>
          <p className="font-medium">Save the same amounts for other classes</p>
          <p className="text-ink-soft">This replaces the amounts they have.</p>
          <div className="mt-2 flex flex-wrap gap-x-5">
            {classes.filter((c) => c.id !== current.id).map((c) => (
              <label key={c.id} className="flex min-h-9 cursor-pointer items-center gap-2 pointer-coarse:min-h-11">
                <input type="checkbox" checked={also.includes(c.id)} onChange={(e) => setAlso(e.target.checked ? [...also, c.id] : also.filter((x) => x !== c.id))} className="size-4.5 accent-school" />{className(c.name)}
              </label>
            ))}
          </div>
        </fieldset>
      )}
      {error && <Notice tone="bad">{error}</Notice>}
      <Button type="submit" size="lg" pending={saving} className="justify-self-start">Save amounts</Button>
    </form>
  );
}
