"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Notice, Tag } from "@/components/ui/status";
import { send } from "@/lib/api";
import { cn } from "@/lib/utils";

type Person = { id: string; name: string; detail: string; status: string; onLeave: boolean };

const choices = {
  present: ["P", "Present", "has-checked:border-ink has-checked:text-ink has-checked:inset-ring has-checked:inset-ring-ink"],
  absent: ["A", "Absent", "has-checked:border-bad has-checked:bg-bad has-checked:text-paper"],
  late: ["L", "Late", "has-checked:border-[#ffc83d] has-checked:bg-[#ffc83d] has-checked:text-ink"],
  half_day: ["½", "Half day", "has-checked:border-note has-checked:bg-note-wash has-checked:text-note"],
} as const;
type Choice = keyof typeof choices;

/** Marks a list of people for one day. Everyone starts present, except those on leave. */
export function MarkForm({ people, path, taken, halfDay }: { people: Person[]; path: string; taken: boolean; halfDay?: boolean }) {
  const router = useRouter();
  const [marks, setMarks] = useState(() => Object.fromEntries(people.map((p) => [p.id, (p.status || (p.onLeave ? "absent" : "present")) as Choice])));
  const [state, setState] = useState<"ready" | "saving" | "saved">("ready");
  const [error, setError] = useState("");
  const shown = (Object.keys(choices) as Choice[]).filter((c) => c !== "half_day" || halfDay);
  const count = (c: Choice) => Object.values(marks).filter((m) => m === c).length;

  async function save(e: React.FormEvent) {
    e.preventDefault();
    setState("saving");
    setError("");
    try {
      await send("PUT", path, { marks: Object.entries(marks).map(([id, status]) => ({ id, status })) });
      setState("saved");
      router.refresh();
    } catch (e) {
      setError((e as Error).message);
      setState("ready");
    }
  }
  return (
    <form method="post" onSubmit={save} className="max-w-3xl">
      <ul className="border-t-2 border-ink">
        {people.map((p) => (
          <li key={p.id} className="border-b border-rule">
            <fieldset className="flex items-center gap-3 py-1.5">
              <legend className="sr-only">{p.name}</legend>
              <span aria-hidden className="min-w-0 flex-1">
                <span className="block font-semibold">{p.name}</span>
                <span className="text-ink-soft">{p.detail}</span>
              </span>
              {p.onLeave && <Tag tone="note">On leave</Tag>}
              <span className="flex shrink-0 gap-1.5">
                {shown.map((c) => (
                  <label key={c} title={choices[c][1]} className={cn("grid size-9 cursor-pointer place-items-center rounded-md border border-rule-strong font-bold text-ink-soft transition-colors duration-150 hover:border-ink has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-focus pointer-coarse:size-11", choices[c][2])}>
                    <input type="radio" name={p.id} value={c} checked={marks[p.id] === c} onChange={() => { setMarks({ ...marks, [p.id]: c }); setState("ready"); }} className="sr-only" />
                    <span aria-hidden>{choices[c][0]}</span><span className="sr-only">{choices[c][1]}</span>
                  </label>
                ))}
              </span>
            </fieldset>
          </li>
        ))}
      </ul>
      <div className="sticky bottom-0 flex flex-wrap items-center gap-x-6 gap-y-2 border-t border-rule-strong bg-paper py-3">
        <Button type="submit" size="lg" pending={state === "saving"}>{taken ? "Save changes" : "Save attendance"}</Button>
        <p>{shown.filter((c) => c === "present" || count(c)).map((c) => `${count(c)} ${choices[c][1].toLowerCase()}`).join(", ")}</p>
        {state === "saved" && <span role="status" className="font-semibold text-good">Saved.</span>}
        {error && <Notice tone="bad" className="w-full">{error}</Notice>}
      </div>
    </form>
  );
}
