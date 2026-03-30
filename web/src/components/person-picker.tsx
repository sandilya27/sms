"use client";

import { useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Field } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { readError } from "@/lib/api";

/** Finds one person by typing part of their name or number, then hands them to the form below it. */
export function PersonPicker<T extends { id: string; name: string }>({ label, path, detail, picked, onPick }: {
  label: string;
  /** Address of the search, which takes `search`. */
  path: string;
  /** What tells two people of the same name apart. */
  detail: (person: T) => string;
  picked: T | null;
  onPick: (person: T | null) => void;
}) {
  const [found, setFound] = useState<T[] | null>(null);
  const [error, setError] = useState("");
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  const latest = useRef("");

  function search(typed: string) {
    const text = typed.trim();
    latest.current = text;
    clearTimeout(timer.current);
    setError("");
    if (text.length < 2) return setFound(null);
    timer.current = setTimeout(async () => {
      try {
        const res = await fetch(`/api/v1${path}?search=${encodeURIComponent(text)}`);
        if (!res.ok) throw await readError(res);
        const people = await res.json();
        if (latest.current === text) setFound(people); // a slow answer must not replace a newer one
      } catch (e) {
        if (latest.current === text) setError(e instanceof TypeError ? "You appear to be offline. Try again." : (e as Error).message);
      }
    }, 250);
  }

  if (picked) {
    return (
      <div className="flex items-center justify-between gap-4 rounded-md bg-school-wash px-4 py-3">
        <p><span className="block font-semibold">{picked.name}</span><span className="text-ink-soft">{detail(picked)}</span></p>
        <Button type="button" variant="outline" size="sm" onClick={() => { setFound(null); onPick(null); }}>Change</Button>
      </div>
    );
  }
  return (
    <div className="grid gap-2">
      <Field label={label} hint="Type part of a name, or a whole number" error={error}>
        <Input type="search" autoComplete="off" maxLength={100} onChange={(e) => search(e.target.value)} onKeyDown={(e) => e.key === "Enter" && e.preventDefault()} />
      </Field>
      <div role="status">
        {found?.length === 0 && <p className="text-ink-soft">Nobody matches.</p>}
        {found && found.length > 0 && <p className="sr-only">{found.length} found</p>}
      </div>
      {found && found.length > 0 && (
        <ul className="divide-y rounded-md border">
          {found.map((p) => (
            <li key={p.id}>
              <button type="button" onClick={() => onPick(p)} className="flex min-h-11 w-full cursor-pointer flex-wrap items-baseline gap-x-3 px-3.5 py-2 text-left transition-colors duration-100 hover:bg-wash">
                <span className="font-medium">{p.name}</span><span className="text-ink-soft">{detail(p)}</span>
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
