"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { Select } from "@/components/ui/input";
import { send } from "@/lib/api";

/** One lesson in the timetable. Choosing saves at once. */
export function LessonPicker({ section, day, periodId, label, value, options }: {
  section: string;
  day: number;
  periodId: string;
  label: string;
  value: string;
  options: { value: string; label: string }[];
}) {
  const router = useRouter();
  const [chosen, setChosen] = useState(value);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  async function choose(next: string) {
    const before = chosen;
    setChosen(next);
    setSaving(true);
    setError("");
    try {
      await send("PUT", `/sections/${section}/timetable`, { day, periodId, assignmentId: next || undefined });
      router.refresh();
    } catch (e) {
      setChosen(before);
      setError((e as Error).message);
    }
    setSaving(false);
  }
  return (
    <>
      <Select aria-label={label} aria-invalid={error ? true : undefined} value={chosen} disabled={saving} onChange={(e) => choose(e.target.value)} className="min-w-28 px-1.5">
        <option value="">Free</option>
        {options.map((o) => <option key={o.value} value={o.value}>{o.label}</option>)}
      </Select>
      {error && <span role="alert" className="mt-1 block max-w-36 text-xs font-medium text-bad">{error}</span>}
    </>
  );
}
