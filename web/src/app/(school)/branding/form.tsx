"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { Avatar, Crest } from "@/components/crest";
import { BellIcon, CalendarCheckIcon, HouseIcon, StudentIcon } from "@/components/icons";
import { Button, buttonVariants } from "@/components/ui/button";
import { Field } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Panel } from "@/components/ui/page";
import { Notice, Tag } from "@/components/ui/status";
import { type Schemas, send } from "@/lib/api";
import { type Look, lookOf, schoolColours } from "@/lib/look";
import { useSubmit } from "@/lib/use-submit";
import { cn } from "@/lib/utils";

const choice = "cursor-pointer rounded-md border border-rule-strong/60 transition-colors duration-150 hover:border-rule-strong has-checked:border-school has-checked:bg-school-wash has-checked:inset-ring has-checked:inset-ring-school has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-focus";
const menus = [["light", "Light"], ["colour", "School colour"], ["dark", "Dark"]] as const;
const corners = [["square", "Square", "rounded-tl-none"], ["soft", "Soft", "rounded-tl-[8px]"], ["round", "Round", "rounded-tl-[18px]"]] as const;

/** Any picture the browser can open becomes a PNG of at most 512 pixels a side, the only kind the API takes. */
async function toPng(file: File) {
  const url = URL.createObjectURL(file);
  try {
    const img = new Image();
    img.src = url;
    await img.decode();
    const scale = Math.min(512 / img.naturalWidth, 512 / img.naturalHeight, 1);
    for (const shrink of [1, 0.5]) { // a photo may still be too big at full size
      const canvas = document.createElement("canvas");
      canvas.width = Math.max(1, Math.round(img.naturalWidth * scale * shrink));
      canvas.height = Math.max(1, Math.round(img.naturalHeight * scale * shrink));
      canvas.getContext("2d")!.drawImage(img, 0, 0, canvas.width, canvas.height);
      const data = canvas.toDataURL("image/png");
      if (data.length < 700_000) return data;
    }
  } catch {
    throw new Error("This file can't be opened as a picture. Use a PNG, JPG or SVG.");
  } finally {
    URL.revokeObjectURL(url);
  }
  throw new Error("This picture is too detailed. Use a simpler version of your logo.");
}

export function BrandingForm({ school, code }: { school: Schemas["MySchool"]; code: string }) {
  const router = useRouter();
  const [look, setLook] = useState<Required<Look>>(school);
  const [saved, setSaved] = useState(false);
  const [logo, setLogo] = useState<{ state: "ready" | "sending"; error?: string }>({ state: "ready" });
  const own = look.colours[0] === "#";
  const change = (next: Partial<Look>) => { setLook({ ...look, ...next }); setSaved(false); };

  const { onSubmit, pending, message, fields } = useSubmit(async () => {
    await send("PUT", "/school/look", { colours: look.colours, menu: look.menu, corners: look.corners, motto: look.motto });
    setSaved(true);
    router.refresh();
  });
  async function saveLogo(file?: File) {
    setLogo({ state: "sending" });
    try {
      const data = file ? await toPng(file) : "";
      if (file) await send("PUT", "/school/logo", { image: data.split(",")[1] });
      else await send("DELETE", "/school/logo");
      setLook((l) => ({ ...l, logo: data }));
      setLogo({ state: "ready" });
      router.refresh();
    } catch (e) {
      setLogo({ state: "ready", error: (e as Error).message });
    }
  }

  return (
    <div className="grid items-start gap-5 xl:grid-cols-[minmax(0,1fr)_27rem]">
      <div className="grid gap-5">
        <Panel title="Logo" note="Saved as soon as you choose it. A square picture with a clear background works best.">
          <div className="flex flex-wrap items-center gap-5">
            <span className="grid size-24 place-items-center rounded-md border bg-wash"><Crest name={school.name} colours={look.colours} logo={look.logo} className="size-18" /></span>
            <div className="grid gap-2">
              <div className="flex flex-wrap gap-2">
                <label className={cn(buttonVariants({ variant: "outline" }), "has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-focus", logo.state === "sending" && "pointer-events-none opacity-55")}>
                  {logo.state === "sending" ? "Saving" : look.logo ? "Replace logo" : "Choose a logo"}
                  <input type="file" accept="image/*" className="sr-only" onChange={(e) => { const f = e.target.files?.[0]; e.target.value = ""; if (f) saveLogo(f); }} />
                </label>
                {look.logo && <Button variant="ghost" disabled={logo.state === "sending"} onClick={() => saveLogo()}>Remove</Button>}
              </div>
              <p className="text-xs text-ink-soft">{look.logo ? "PNG, JPG or SVG." : "Until then we show your initials on a shield."}</p>
            </div>
          </div>
          {logo.error && <Notice tone="bad" className="mt-4">{logo.error}</Notice>}
        </Panel>

        <form method="post" onSubmit={onSubmit}>
          <Panel>
            <div className="grid gap-7">
              <fieldset>
                <legend className="mb-2 text-lg font-semibold">Colour</legend>
                <div className="grid grid-cols-2 gap-2 sm:grid-cols-3">
                  {schoolColours.map((c) => (
                    <label key={c} className={cn(choice, "flex h-11 items-center gap-2.5 px-3")}>
                      <input type="radio" name="colours" value={c} checked={look.colours === c} onChange={() => change({ colours: c })} className="sr-only" />
                      <span aria-hidden data-colours={c} className="size-5 rounded-full bg-school" />{c[0].toUpperCase() + c.slice(1)}
                    </label>
                  ))}
                  <label className={cn(choice, "flex h-11 items-center gap-2.5 px-3", own && "border-school bg-school-wash inset-ring inset-ring-school")}>
                    <input type="color" value={own ? look.colours : "#7a5a12"} onChange={(e) => change({ colours: e.target.value })} onClick={(e) => { if (!own) change({ colours: e.currentTarget.value }); }} className="size-5 cursor-pointer appearance-none overflow-hidden rounded-full border-0 bg-transparent p-0 [&::-moz-color-swatch]:border-0 [&::-webkit-color-swatch]:border-0 [&::-webkit-color-swatch-wrapper]:p-0" />
                    Your own
                  </label>
                </div>
                <p className="mt-2 text-xs text-ink-soft">Light colours are darkened until white text on them is easy to read.</p>
                {fields.colours && <p className="mt-1 text-xs font-medium text-bad">{fields.colours}</p>}
              </fieldset>

              <fieldset>
                <legend className="mb-2 text-lg font-semibold">Menu</legend>
                <div className="grid grid-cols-3 gap-2">
                  {menus.map(([value, name]) => (
                    <label key={value} className={cn(choice, "p-2 text-center text-xs font-medium")}>
                      <input type="radio" name="menu" value={value} checked={look.menu === value} onChange={() => change({ menu: value })} className="sr-only" />
                      <span aria-hidden {...lookOf({ ...look, menu: value })} className="mb-2 flex h-16 overflow-hidden rounded-sm border bg-canvas">
                        <span className="grid w-2/5 content-start gap-1 bg-menu p-1.5"><span className="h-1.5 rounded-full bg-menu-on" /><span className="h-1.5 w-3/4 rounded-full bg-menu-ink/40" /><span className="h-1.5 w-3/5 rounded-full bg-menu-ink/40" /></span>
                      </span>
                      {name}
                    </label>
                  ))}
                </div>
              </fieldset>

              <fieldset>
                <legend className="mb-2 text-lg font-semibold">Corners</legend>
                <div className="grid grid-cols-3 gap-2">
                  {corners.map(([value, name, shape]) => (
                    <label key={value} className={cn(choice, "flex h-11 items-center gap-3 px-3")}>
                      <input type="radio" name="corners" value={value} checked={look.corners === value} onChange={() => change({ corners: value })} className="sr-only" />
                      <span aria-hidden className={cn("size-5 border-t-2 border-l-2 border-ink", shape)} />{name}
                    </label>
                  ))}
                </div>
              </fieldset>

              <Field label="Motto" hint="Shown under your school's name. Leave it empty if you don't use one." error={fields.motto}>
                <Input name="motto" maxLength={80} value={look.motto} onChange={(e) => change({ motto: e.target.value })} />
              </Field>

              {message && <Notice tone="bad">{message}</Notice>}
              <div className="flex items-center gap-4">
                <Button type="submit" size="lg" pending={pending}>Save look</Button>
                {saved && <span role="status" className="font-medium text-good">Saved.</span>}
              </div>
            </div>
          </Panel>
        </form>
      </div>

      <div className="grid gap-5 xl:sticky xl:top-24">
        <Preview name={school.name} look={look} />
        <Panel title="Your sign-in page" note="Share this address with families and staff. It shows your logo, name and colour.">
          <Link href={`/s/${code}`} className="link font-mono break-all">{`/s/${code}`}</Link>
        </Panel>
      </div>
    </div>
  );
}

/** A small copy of the app, dressed in the look being chosen. The names in it are made up. */
function Preview({ name, look }: { name: string; look: Look }) {
  return (
    <figure>
      <div aria-hidden {...lookOf(look)} className="grid grid-cols-[8.5rem_minmax(0,1fr)] overflow-hidden rounded-lg border bg-canvas text-xs text-ink">
        <div className="border-r border-menu-line bg-menu p-3 text-menu-ink">
          <Crest name={name} colours={look.colours} logo={look.logo} className="size-9" />
          <p className="mt-2 leading-tight font-semibold text-menu-strong">{name}</p>
          {look.motto && <p className="mt-0.5 leading-snug">{look.motto}</p>}
          <ul className="mt-4 grid gap-0.5 font-medium">
            <li className="flex h-7 items-center gap-2 rounded-md bg-menu-on px-2 text-menu-on-ink"><HouseIcon weight="fill" className="size-4" />Home</li>
            <li className="flex h-7 items-center gap-2 px-2"><StudentIcon className="size-4" />Students</li>
            <li className="flex h-7 items-center gap-2 px-2"><CalendarCheckIcon className="size-4" />Attendance</li>
          </ul>
        </div>
        <div>
          <div className="flex h-11 items-center justify-end gap-2 border-b bg-paper px-3"><BellIcon className="size-4.5" /><Avatar name="Kavita Menon" className="size-7 text-[0.6875rem]" /></div>
          <div className="grid gap-3 p-3">
            <div className="rounded-lg bg-school-deep p-3 text-white">
              <p className="font-semibold">Attendance</p>
              <div className="mt-2 flex h-9 items-end gap-1">{[4, 7, 3, 5, 9, 4, 6].map((n, i) => <span key={i} style={{ height: `${n * 11}%` }} className={cn("flex-1 rounded-t-[2px]", i === 6 ? "bg-white" : "bg-white/38")} />)}</div>
            </div>
            <div className="divide-y rounded-lg border bg-paper">
              <p className="flex items-center justify-between px-3 py-2"><span className="font-medium">Class 5 A</span><Tag tone="good">Taken</Tag></p>
              <p className="flex items-center justify-between px-3 py-2"><span className="font-medium">Class 5 B</span><Tag tone="warn">To take</Tag></p>
            </div>
            <span className="w-fit rounded-md bg-school px-3 py-2 font-medium text-white">Save attendance</span>
          </div>
        </div>
      </div>
      <figcaption className="mt-2 text-xs text-ink-soft">Preview, with sample content</figcaption>
    </figure>
  );
}
