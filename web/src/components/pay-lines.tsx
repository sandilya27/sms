"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { moneyPattern } from "@/components/send-form";
import { Button } from "@/components/ui/button";
import { Field } from "@/components/ui/field";
import { Input, Select } from "@/components/ui/input";
import { Notice } from "@/components/ui/status";
import { ApiError, type Schemas, send } from "@/lib/api";
import { plainRupees, rupees, toPaise } from "@/lib/format";

type Kind = Schemas["PayLine"]["kind"];
type Row = { kind: Kind; name: string; amount: string };
const groups = [["earning", "Earnings", "Add an earning"], ["deduction", "Deductions", "Add a deduction"]] as const;

const toRows = (lines: Schemas["PayLine"][]): Row[] => lines.map((l) => ({ kind: l.kind, name: l.name, amount: plainRupees(l.amount) }));
const toLines = (rows: Row[]) => rows.map((r) => ({ kind: r.kind, name: r.name, amount: toPaise(r.amount) }));

function Lines({ rows, setRows, most }: { rows: Row[]; setRows: (rows: Row[]) => void; most: number }) {
  const set = (at: number, change: Partial<Row>) => setRows(rows.map((r, i) => (i === at ? { ...r, ...change } : r)));
  return groups.map(([kind, title, add]) => (
    <fieldset key={kind}>
      <legend className="mb-2 font-semibold">{title}</legend>
      <ul className="grid gap-3">
        {rows.map((r, i) => r.kind === kind && (
          <li key={i} className="grid grid-cols-[minmax(0,1fr)_auto] items-center gap-2 sm:grid-cols-[minmax(0,1fr)_8rem_auto]">
            <Input aria-label={`${title}, name`} placeholder="What it is for" value={r.name} onChange={(e) => set(i, { name: e.target.value })} required maxLength={60} className="max-sm:col-span-full" />
            <Input aria-label={`${r.name || title}, rupees`} placeholder="Rupees" value={r.amount} onChange={(e) => set(i, { amount: e.target.value })} required inputMode="decimal" autoComplete="off" pattern={moneyPattern} title="An amount in rupees, such as 12,500" className="text-right" />
            <Button type="button" variant="ghost" size="sm" aria-label={`Remove ${r.name || "this line"}`} onClick={() => setRows(rows.filter((_, x) => x !== i))}>Remove</Button>
          </li>
        ))}
      </ul>
      <Button type="button" variant="outline" size="sm" disabled={rows.length >= most} className="mt-3" onClick={() => setRows([...rows, { kind, name: "", amount: "" }])}>{add}</Button>
    </fieldset>
  ));
}

function useSave() {
  const router = useRouter();
  const [state, setState] = useState<{ saving?: boolean; saved?: boolean; error?: string }>({});
  async function save(e: React.FormEvent, path: string, body: unknown) {
    e.preventDefault();
    setState({ saving: true });
    try {
      await send("PUT", path, body);
      setState({ saved: true });
      router.refresh();
    } catch (e) {
      setState({ error: Object.values((e as ApiError).fields ?? {}).join(" ") || (e as Error).message });
    }
  }
  return { ...state, save };
}

/** Sets what someone earns in a full month, from a month on. */
export function SalaryForm({ employee, current, months, since }: { employee: string; current: Schemas["PayLine"][]; months: { value: string; label: string }[]; since: string }) {
  const [rows, setRows] = useState<Row[]>(current.length ? toRows(current) : [{ kind: "earning", name: "Basic pay", amount: "" }]);
  const [from, setFrom] = useState(since);
  const { save, saving, saved, error } = useSave();
  const net = rows.reduce((n, r) => n + (r.kind === "earning" ? 1 : -1) * (toPaise(r.amount) || 0), 0);
  return (
    <form method="post" onSubmit={(e) => save(e, `/employees/${employee}/salary`, { since: from, lines: toLines(rows) })} className="grid gap-6">
      <Lines rows={rows} setRows={setRows} most={20} />
      <p className="flex items-baseline justify-between gap-4 rounded-md bg-school-wash px-4 py-3 font-semibold"><span>Take-home pay in a full month</span><span className="text-xl">{rupees(net)}</span></p>
      <div className="max-w-xs"><Field label="First month it is paid" hint="Earlier months keep the old salary"><Select value={from} onChange={(e) => setFrom(e.target.value)}>{months.map((m) => <option key={m.value} value={m.value}>{m.label}</option>)}</Select></Field></div>
      {error && <Notice tone="bad">{error}</Notice>}
      {saved && <Notice tone="good">Saved. Months still being prepared use it already.</Notice>}
      <Button type="submit" pending={saving} className="justify-self-start">Save salary</Button>
    </form>
  );
}

/** Changes one person's days and one-off lines while the month is a draft. */
export function PayslipForm({ slip }: { slip: Schemas["Payslip"] }) {
  const [rows, setRows] = useState<Row[]>(toRows(slip.lines.filter((l) => l.extra)));
  const [byHand, setByHand] = useState(slip.daysByHand);
  const [days, setDays] = useState(String(slip.unpaidDays));
  const { save, saving, saved, error } = useSave();
  return (
    <form method="post" onSubmit={(e) => save(e, `/payslips/${slip.id}`, { unpaidDays: byHand ? Number(days) : null, extras: toLines(rows) })} className="grid gap-6">
      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-1">
        <Field label="Unpaid days"><Select value={byHand ? "hand" : "count"} onChange={(e) => setByHand(e.target.value === "hand")}><option value="count">Count from attendance and leave</option><option value="hand">Type the number</option></Select></Field>
        {byHand && <Field label="Number of unpaid days" hint="Half days count as 0.5"><Input type="number" inputMode="decimal" min={0} max={slip.days} step={0.5} required value={days} onChange={(e) => setDays(e.target.value)} /></Field>}
      </div>
      <p className="text-ink-soft">Lines below are for this month only, such as a bonus or an advance to take back.</p>
      <Lines rows={rows} setRows={setRows} most={10} />
      {error && <Notice tone="bad">{error}</Notice>}
      {saved && <Notice tone="good">Saved.</Notice>}
      <Button type="submit" pending={saving} className="justify-self-start">Save changes</Button>
    </form>
  );
}
