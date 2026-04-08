"use client";

import { createContext, useContext, useEffect, useRef, useState } from "react";
import { Preview } from "@/components/preview";
import { lookOf, schoolColours } from "@/lib/look";
import { cn } from "@/lib/utils";

const names: Record<(typeof schoolColours)[number], string> = { bottle: "Bottle green", maroon: "Maroon", navy: "Navy", royal: "Royal blue", plum: "Plum", teal: "Teal", rust: "Rust", slate: "Slate" };

type Choice = { name: string; colours: string; setName: (name: string) => void; setColours: (colours: string) => void };
const Look = createContext<Choice>({ name: "", colours: "bottle", setName: () => {}, setColours: () => {} });

/** The public site wears the colour and name the visitor picks, the way the product wears a school's. */
export function SiteLook({ children }: { children: React.ReactNode }) {
  const [name, setName] = useState("");
  const [colours, setColours] = useState<string>("bottle");
  return (
    <Look value={{ name, colours, setName, setColours }}>
      <div {...lookOf({ colours })} className="min-h-dvh bg-paper text-base text-ink">{children}</div>
    </Look>
  );
}

/** What the visitor typed, in the middle of a heading. */
export function SchoolName() {
  return useContext(Look).name.trim() || "your school";
}

export function TryIt() {
  const { name, colours, setName, setColours } = useContext(Look);
  const input = useRef<HTMLInputElement>(null);
  // Someone quick may type before the page is ready to listen.
  useEffect(() => { if (input.current?.value) setName(input.current.value); }, [setName]);
  return (
    <div className="on-dark grid max-w-md gap-5">
      <div>
        <label htmlFor="try-name" className="mb-1.5 block text-sm font-medium">Your school&apos;s name</label>
        <input ref={input} id="try-name" value={name} onChange={(e) => setName(e.target.value)} maxLength={60} autoComplete="organization" placeholder="Type it here" className="h-12 w-full rounded-md border border-white/55 bg-white/10 px-4 text-lg text-white caret-white placeholder:text-white/70 hover:border-white" />
      </div>
      <fieldset>
        <legend className="mb-1 text-sm font-medium">Its colour</legend>
        <div className="-ml-2 grid grid-cols-8 sm:w-88">
          {schoolColours.map((c) => (
            <label key={c} title={names[c]} className="grid h-11 cursor-pointer place-items-center rounded-full has-focus-visible:outline-2 has-focus-visible:outline-white">
              <input type="radio" name="try-colour" value={c} checked={colours === c} onChange={() => setColours(c)} className="sr-only" />
              <span aria-hidden data-colours={c} className={cn("size-7 rounded-full border-2 border-white/60 bg-(--pick) transition-transform duration-150", colours === c && "scale-125 border-white")} />
              <span className="sr-only">{names[c]}</span>
            </label>
          ))}
        </div>
      </fieldset>
    </div>
  );
}

export function TryPreview() {
  const { name, colours } = useContext(Look);
  return <Preview name={name.trim() || "Your School"} look={{ colours, menu: "light", corners: "soft" }} />;
}
