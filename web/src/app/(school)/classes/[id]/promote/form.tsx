"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Select } from "@/components/ui/input";
import { Notice, Tag } from "@/components/ui/status";
import { type Schemas, send } from "@/lib/api";
import { className } from "@/lib/format";
import { cn } from "@/lib/utils";

/** Chooses next year's section for each student. "" means decide later. */
export function PromoteForm({ path, promotion: p }: { path: string; promotion: Schemas["Promotion"] }) {
  const router = useRouter();
  const up = p.sections.filter((s) => !s.repeats), again = p.sections.filter((s) => s.repeats);
  // The same letter in the next class, or its first section.
  const letter = p.section.slice(p.class.length + 1);
  const usual = (up.find((s) => s.section.endsWith(" " + letter)) ?? up[0])?.id ?? "";
  // Someone who didn't pass is left for a person to decide.
  const [to, setTo] = useState<Record<string, string>>(() => Object.fromEntries(p.students.map((s) => [s.id, s.nextSectionId ?? (s.passed === false ? "" : usual)])));
  const [state, setState] = useState<"ready" | "saving" | "saved">("ready");
  const [error, setError] = useState("");

  const wasHere = (section: string) => p.students.filter((s) => s.nextSectionId === section).length;
  const seats = (s: Schemas["PromotionSection"]) => s.students - wasHere(s.id) + p.students.filter((x) => to[x.id] === s.id).length;
  const leaving = p.students.filter((s) => to[s.id] === "leaving").length, undecided = p.students.filter((s) => !to[s.id]).length;
  const over = p.sections.some((s) => seats(s) > s.capacity);

  async function save(e: React.FormEvent) {
    e.preventDefault();
    setState("saving");
    setError("");
    try {
      await send("PUT", path, { students: p.students.filter((s) => to[s.id]).map((s) => (to[s.id] === "leaving" ? { id: s.id, leaving: true } : { id: s.id, sectionId: to[s.id], leaving: false })) });
      setState("saved");
      router.refresh();
    } catch (e) {
      setError((e as Error).message);
      setState("ready");
    }
  }
  return (
    <form method="post" onSubmit={save} className="grid items-start gap-5 xl:grid-cols-[minmax(0,1fr)_20rem]">
      <ul className="rounded-lg border bg-paper">
        {p.students.map((s) => (
          <li key={s.id} className="grid items-center gap-x-4 gap-y-2 border-b border-rule px-5 py-3 last:border-0 sm:grid-cols-[minmax(0,1fr)_9rem_15rem]">
            <span><span className="block font-medium">{s.name}</span><span className="text-ink-soft">{s.admissionNo}</span></span>
            <span className="text-ink-soft">{s.percent === null ? "No results" : <>{s.exam} {s.percent}%{!s.passed && <span className="block"><Tag tone="warn">Needs to improve</Tag></span>}</>}</span>
            <Select aria-label={`Next year for ${s.name}`} value={to[s.id]} onChange={(e) => { setTo({ ...to, [s.id]: e.target.value }); setState("ready"); }}>
              {!s.nextSectionId && <option value="">Decide later</option>}
              {up.length > 0 && <optgroup label="Moves up">{up.map((x) => <option key={x.id} value={x.id}>{className(x.section)}</option>)}</optgroup>}
              {again.length > 0 && <optgroup label="Repeats the class">{again.map((x) => <option key={x.id} value={x.id}>{className(x.section)} again</option>)}</optgroup>}
              <option value="leaving">Leaves the school</option>
            </Select>
          </li>
        ))}
      </ul>
      <section aria-label="Summary" className="grid gap-4 rounded-lg border bg-paper p-5 xl:sticky xl:top-20">
        {!p.nextClass && <p className="text-ink-soft">{className(p.class)} is the highest class, so students repeat it or leave.</p>}
        <ul className="grid gap-2">
          {p.sections.map((s) => (
            <li key={s.id} className="flex justify-between gap-4"><span className="font-medium">{className(s.section)}{s.repeats && " again"}</span><span className={cn(seats(s) > s.capacity ? "font-semibold text-bad" : "text-ink-soft")}>{seats(s)} of {s.capacity} seats</span></li>
          ))}
          <li className="flex justify-between gap-4 border-t pt-2"><span className="font-medium">Leaving</span><span className="text-ink-soft">{leaving}</span></li>
          <li className="flex justify-between gap-4"><span className="font-medium">To decide later</span><span className="text-ink-soft">{undecided}</span></li>
        </ul>
        {leaving > 0 && <Notice tone="warn">{`${leaving} ${leaving === 1 ? "student" : "students"} will be recorded as left from today. They come off this year's registers and lose their sign-in.`}</Notice>}
        {over && <Notice tone="bad">A section has more students than seats. Move some, or add seats to it under Classes.</Notice>}
        {error && <Notice tone="bad">{error}</Notice>}
        <Button type="submit" size="lg" pending={state === "saving"} disabled={over || undecided === p.students.length}>{leaving ? "Save places and leavers" : "Save places"}</Button>
        {state === "saved" && <span role="status" className="font-semibold text-good">Saved.</span>}
      </section>
    </form>
  );
}
