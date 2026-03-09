"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { Avatar } from "@/components/crest";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Notice } from "@/components/ui/status";
import { type Schemas, send } from "@/lib/api";
import { cn } from "@/lib/utils";

type Row = { absent: boolean; score: string; internal: string };
const number = (text: string) => (text.trim() === "" ? null : Number(text));

/** Marks for one paper, like a spreadsheet: Enter and the arrow keys move down the column. */
export function MarksForm({ path, sheet }: { path: string; sheet: Schemas["MarkSheet"] }) {
  const router = useRouter();
  const [rows, setRows] = useState<Record<string, Row>>(() => Object.fromEntries(sheet.students.map((s) => [s.id, { absent: s.absent, score: String(s.score ?? ""), internal: String(s.internal ?? "") }])));
  const [changed, setChanged] = useState<ReadonlySet<string>>(new Set());
  const [state, setState] = useState<"ready" | "saving" | "saved">("ready");
  const [error, setError] = useState("");

  // A reload or a closed tab would lose what was typed.
  useEffect(() => {
    if (changed.size === 0) return;
    const warn = (e: BeforeUnloadEvent) => e.preventDefault();
    window.addEventListener("beforeunload", warn);
    return () => window.removeEventListener("beforeunload", warn);
  }, [changed]);

  function set(id: string, change: Partial<Row>) {
    setRows({ ...rows, [id]: { ...rows[id], ...change } });
    setChanged(new Set(changed).add(id));
    setState("ready");
  }
  function move(e: React.KeyboardEvent<HTMLInputElement>, row: number, column: string) {
    const step = { Enter: 1, ArrowDown: 1, ArrowUp: -1 }[e.key];
    if (!step) return;
    e.preventDefault(); // Enter must not send the form, and arrows must not change the number
    for (let i = row + step; i >= 0 && i < sheet.students.length; i += step) {
      const next = document.getElementById(`${column}-${i}`) as HTMLInputElement | null;
      if (next && !next.disabled) { next.focus(); next.select(); return; }
    }
  }
  async function save(e: React.FormEvent) {
    e.preventDefault();
    setState("saving");
    setError("");
    try {
      // Only what was touched, so two teachers on one sheet don't undo each other.
      await send("PUT", path, { marks: [...changed].map((id) => ({ id, absent: rows[id].absent, score: rows[id].absent ? null : number(rows[id].score), internal: number(rows[id].internal) })) });
      setChanged(new Set());
      setState("saved");
      router.refresh();
    } catch (e) {
      setError((e as Error).message);
      setState("ready");
    }
  }

  const done = Object.values(rows).filter((r) => (r.absent || r.score) && (!sheet.internalMax || r.internal)).length;
  const box = (id: string, name: string, i: number, column: "score" | "internal", max: number, label: string) => (
    <Input id={`${column}-${i}`} type="number" inputMode="decimal" min={0} max={max} step={0.5} aria-label={`${label}, ${name}`} placeholder={column === "score" && rows[id].absent ? "Absent" : undefined}
      value={column === "score" && rows[id].absent ? "" : rows[id][column]} disabled={sheet.published || state === "saving" || (column === "score" && rows[id].absent)}
      onChange={(e) => set(id, { [column]: e.target.value })} onKeyDown={(e) => move(e, i, column)} onWheel={(e) => e.currentTarget.blur()} className="text-right" />
  );
  const columns = cn("grid items-center gap-x-3 px-3 sm:px-5", sheet.internalMax ? "grid-cols-[minmax(0,1fr)_4rem_5rem_5rem] sm:grid-cols-[minmax(0,1fr)_6rem_8rem_8rem]" : "grid-cols-[minmax(0,1fr)_4rem_6rem] sm:grid-cols-[minmax(0,1fr)_6rem_8rem]");
  return (
    <form method="post" onSubmit={save} className="max-w-4xl">
      <div className="rounded-lg border bg-paper">
        <div aria-hidden className={cn(columns, "min-h-10 rounded-t-lg border-b bg-wash text-xs font-medium text-ink-soft")}>
          <span>Student</span><span className="text-center">Absent</span><span className="text-right">Exam / {sheet.maxMarks}</span>{sheet.internalMax > 0 && <span className="text-right">Internal / {sheet.internalMax}</span>}
        </div>
        <ul>
          {sheet.students.map((s, i) => (
            <li key={s.id} className={cn(columns, "border-b border-rule py-2 last:border-0")}>
              <span className="flex min-w-0 items-center gap-3">
                <Avatar name={s.name} className="hidden size-9 text-xs sm:grid" />
                <span className="min-w-0"><span className="block font-medium break-words">{s.name}</span><span className="text-ink-soft">{s.admissionNo}</span></span>
              </span>
              <label className="grid min-h-9 cursor-pointer place-items-center pointer-coarse:min-h-11">
                <input type="checkbox" checked={rows[s.id].absent} disabled={sheet.published || state === "saving"} onChange={(e) => set(s.id, { absent: e.target.checked, score: "" })} className="size-4.5 accent-school" />
                <span className="sr-only">{s.name} was absent</span>
              </label>
              {box(s.id, s.name, i, "score", sheet.maxMarks, "Exam marks")}
              {sheet.internalMax > 0 && box(s.id, s.name, i, "internal", sheet.internalMax, "Internal marks")}
            </li>
          ))}
        </ul>
      </div>
      {!sheet.published && (
        <div className="sticky bottom-[calc(4rem+env(safe-area-inset-bottom))] mt-3 flex flex-wrap items-center gap-x-6 gap-y-2 rounded-lg border bg-paper px-3 py-3 shadow-float sm:px-5 lg:bottom-4">
          <Button type="submit" size="lg" pending={state === "saving"} disabled={changed.size === 0}>Save marks</Button>
          <p>{done} of {sheet.students.length} entered{changed.size > 0 && <span className="text-ink-soft">, {changed.size} not saved</span>}</p>
          {state === "saved" && <span role="status" className="font-semibold text-good">Saved.</span>}
          {error && <Notice tone="bad" className="w-full">{error}</Notice>}
        </div>
      )}
    </form>
  );
}
