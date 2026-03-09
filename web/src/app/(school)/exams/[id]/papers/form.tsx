"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Notice } from "@/components/ui/status";
import { ApiError, type Schemas, send } from "@/lib/api";
import { className } from "@/lib/format";

type Row = { on: boolean; maxMarks: string; internalMax: string; date: string; startsAt: string; endsAt: string };

export function PapersForm({ exam, current, classes, subjects }: { exam: Schemas["Exam"]; current: Schemas["Named"]; classes: Schemas["Named"][]; subjects: Schemas["Named"][] }) {
  const router = useRouter();
  const [rows, setRows] = useState<Record<string, Row>>(() => Object.fromEntries(subjects.map((s) => {
    const p = exam.papers.find((p) => p.classId === current.id && p.subjectId === s.id);
    return [s.id, { on: Boolean(p), maxMarks: String(p?.maxMarks ?? 100), internalMax: String(p?.internalMax ?? 0), date: p?.date ?? "", startsAt: p?.startsAt ?? "", endsAt: p?.endsAt ?? "" }];
  })));
  const [also, setAlso] = useState<string[]>([]);
  const [state, setState] = useState<"ready" | "saving" | "saved">("ready");
  const [error, setError] = useState<ApiError | null>(null);
  const chosen = subjects.filter((s) => rows[s.id].on);

  const set = (id: string, change: Partial<Row>) => { setRows({ ...rows, [id]: { ...rows[id], ...change } }); setState("ready"); };

  async function save(e: React.FormEvent) {
    e.preventDefault();
    setState("saving");
    setError(null);
    try {
      await send("PUT", `/exams/${exam.id}/papers`, {
        classIds: [current.id, ...also],
        papers: chosen.map(({ id }) => ({ subjectId: id, maxMarks: Number(rows[id].maxMarks), internalMax: Number(rows[id].internalMax), date: rows[id].date, startsAt: rows[id].startsAt, endsAt: rows[id].endsAt })),
      });
      setState("saved");
      setAlso([]);
      router.refresh();
    } catch (e) {
      setError(e as ApiError);
      setState("ready");
    }
  }

  const problem = (id: string) => {
    const at = `papers[${chosen.findIndex((s) => s.id === id)}].`;
    return Object.entries(error?.fields ?? {}).find(([name]) => name.startsWith(at))?.[1];
  };
  return (
    <form method="post" onSubmit={save}>
      <ul className="rounded-lg border bg-paper">
        {subjects.map((s) => {
          const r = rows[s.id], bad = r.on ? problem(s.id) : undefined;
          const field = (key: keyof Row, label: string, props: React.ComponentProps<"input">) => (
            <label className="grid gap-1 text-xs text-ink-soft">{label}
              <Input value={r[key] as string} aria-label={`${label}, ${s.name}`} onChange={(e) => set(s.id, { [key]: e.target.value })} {...props} />
            </label>
          );
          return (
            <li key={s.id} className="grid gap-3 border-b border-rule px-5 py-4 last:border-0 lg:grid-cols-[12rem_minmax(0,1fr)] lg:items-center">
              <label className="flex min-h-9 cursor-pointer items-center gap-3 font-medium pointer-coarse:min-h-11">
                <input type="checkbox" checked={r.on} onChange={(e) => set(s.id, { on: e.target.checked })} className="size-4.5 accent-school" />{s.name}
              </label>
              {r.on && (
                <div className="grid grid-cols-2 gap-3 sm:grid-cols-[6rem_6rem_minmax(9rem,12rem)_7.5rem_7.5rem]">
                  {field("maxMarks", "Exam marks", { type: "number", min: 1, max: 1000, required: true, inputMode: "numeric" })}
                  {field("internalMax", "Internal marks", { type: "number", min: 0, max: 1000, required: true, inputMode: "numeric" })}
                  <div className="max-sm:col-span-2">{field("date", "Date", { type: "date", min: exam.yearStarts, max: exam.yearEnds })}</div>
                  {field("startsAt", "Starts", { type: "time", required: Boolean(r.date) })}
                  {field("endsAt", "Ends", { type: "time", required: Boolean(r.date) })}
                  {bad && <p role="alert" className="col-span-full text-xs font-medium text-bad">{bad}</p>}
                </div>
              )}
            </li>
          );
        })}
      </ul>
      {classes.length > 1 && (
        <fieldset className="mt-5 rounded-lg border bg-paper px-5 py-4">
          <legend className="sr-only">Other classes</legend>
          <p className="font-medium">Save the same papers for other classes</p>
          <p className="text-ink-soft">This replaces the papers they have.</p>
          <div className="mt-2 flex flex-wrap gap-x-5">
            {classes.filter((c) => c.id !== current.id).map((c) => (
              <label key={c.id} className="flex min-h-9 cursor-pointer items-center gap-2 pointer-coarse:min-h-11">
                <input type="checkbox" checked={also.includes(c.id)} onChange={(e) => setAlso(e.target.checked ? [...also, c.id] : also.filter((x) => x !== c.id))} className="size-4.5 accent-school" />{className(c.name)}
              </label>
            ))}
          </div>
        </fieldset>
      )}
      <div className="mt-5 flex flex-wrap items-center gap-4">
        <Button type="submit" size="lg" pending={state === "saving"}>{`Save ${chosen.length} ${chosen.length === 1 ? "paper" : "papers"}`}</Button>
        {state === "saved" && <span role="status" className="font-semibold text-good">Saved.</span>}
        {error && <Notice tone="bad" className="w-full">{error.message}</Notice>}
      </div>
    </form>
  );
}
