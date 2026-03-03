"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import { Button, buttonVariants } from "@/components/ui/button";
import { Field } from "@/components/ui/field";
import { Input, Select } from "@/components/ui/input";
import { Notice, Tag } from "@/components/ui/status";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { ApiError, type Schemas, send } from "@/lib/api";
import { className } from "@/lib/format";
import { useSubmit } from "@/lib/use-submit";

type Preview = Schemas["ImportPreview"];
type Source = { csv: string; yearId?: string; name: string };
const unplaced = "none"; // the choice to add students without a class; "" means not chosen yet

/** Three steps: choose a file, match its columns, then match its classes and import. */
export function ImportForm({ path, list, years, currentYear }: { path: string; list: string; years?: Schemas["AcademicYear"][]; currentYear?: string }) {
  const router = useRouter();
  const [source, setSource] = useState<Source>();
  const [preview, setPreview] = useState<Preview>();
  const [columns, setColumns] = useState<string[]>([]);
  const [classes, setClasses] = useState<Record<string, string>>();
  const [result, setResult] = useState<Schemas["ImportResult"]>();
  const step = !source || !preview ? 1 : !classes ? 2 : 3;

  const title = useRef<HTMLHeadingElement>(null), before = useRef(step);
  useEffect(() => {
    if (before.current !== step) title.current?.focus(); // so keyboard and screen reader users land on the new step
    before.current = step;
  }, [step]);

  const body = (s: Source, extra?: object) => ({ csv: s.csv, ...(s.yearId && { yearId: s.yearId }), ...extra });

  const choose = useSubmit(async ({ yearId }, form) => {
    setResult(undefined);
    const file = (form.elements.namedItem("file") as HTMLInputElement).files![0];
    if (file.size > 800_000) throw new ApiError(0, "This file is too large. Split it and import each part.");
    const next = { csv: await file.text(), yearId, name: file.name };
    const p = await send<Preview>("POST", path + "/preview", body(next));
    setSource(next);
    setPreview(p);
    setColumns(p.columns.map((c) => c.field));
    setClasses(undefined);
  });

  const match = useSubmit(async () => {
    const p = await send<Preview>("POST", path + "/preview", body(source!, { columns }));
    setPreview(p);
    setClasses(Object.fromEntries(p.classes.map((c) => [c.value, c.sectionId ?? (c.matched ? unplaced : "")])));
  });

  const save = useSubmit(async () => {
    const chosen = Object.entries(classes!).map(([value, id]) => ({ value, ...(id !== unplaced && { sectionId: id }) }));
    setResult(await send("POST", path, body(source!, { columns, ...(years && { classes: chosen }) })));
    setSource(undefined);
    setPreview(undefined);
    setClasses(undefined);
    router.refresh();
  });

  const heading = (text: string) => <h2 ref={title} tabIndex={-1} className="text-lg font-semibold outline-none">{`Step ${step} of 3: ${text}`}</h2>;

  if (step === 1) {
    return (
      <div className="grid content-start gap-6">
        {result && result.added > 0 && (
          <Notice tone="good">{result.added} {result.added === 1 ? "person" : "people"} added. <Link href={list} className="underline">See the list</Link></Notice>
        )}
        {result && result.errors.length > 0 && <Problems errors={result.errors} />}
        <form method="post" onSubmit={choose.onSubmit} className="grid max-w-xl gap-4 rounded-lg border bg-paper p-5">
          {heading(result?.errors.length ? "choose the corrected file" : "choose a file")}
          {choose.message && <Notice tone="bad">{choose.message}</Notice>}
          {years && (
            <Field label="Year the classes belong to">
              <Select name="yearId" required defaultValue={currentYear}>{years.map((y) => <option key={y.id} value={y.id}>{y.name}</option>)}</Select>
            </Field>
          )}
          <Field label="CSV file" hint="Up to 2,000 people. In Excel, choose Save as, then CSV UTF-8.">
            <Input name="file" type="file" accept=".csv,.txt,.tsv,text/csv" required className="py-1.5" />
          </Field>
          <div className="flex gap-3">
            <Button type="submit" pending={choose.pending}>Next</Button>
            <Link href={list} className={buttonVariants({ variant: "ghost" })}>Cancel</Link>
          </div>
        </form>
      </div>
    );
  }

  const { fields, people } = preview!;
  const skipped = preview!.columns.filter((_, i) => !columns[i]);
  if (step === 2) {
    const missing = fields.filter((f) => f.required && !columns.includes(f.name));
    return (
      <form method="post" onSubmit={match.onSubmit} className="grid content-start gap-5">
        <div>
          {heading("match the columns")}
          <p className="mt-1 text-ink-soft">{source!.name} has {people.toLocaleString("en-IN")} {people === 1 ? "person" : "people"}. Check where each column goes. We remember this for your next file.</p>
        </div>
        <Table label="Columns in your file">
          <TableHeader><tr><TableHead>Your column</TableHead><TableHead>Goes to</TableHead></tr></TableHeader>
          <TableBody>
            {preview!.columns.map((c, i) => (
              <TableRow key={i}>
                <TableCell className="max-w-64 break-words"><span className="block font-semibold">{c.heading || "(no heading)"}</span><span className="text-ink-soft">{c.examples.join(", ") || "Empty"}</span></TableCell>
                <TableCell className="w-60">
                  <Select aria-label={`${c.heading} goes to`} value={columns[i]} onChange={(e) => setColumns(columns.map((old, n) => (n === i ? e.target.value : old)))} className={columns[i] ? "min-w-44 font-semibold" : "min-w-44 text-ink-soft"}>
                    <option value="">Don&apos;t import</option>
                    {fields.map((f) => <option key={f.name} value={f.name} disabled={columns.includes(f.name) && columns[i] !== f.name}>{f.label}</option>)}
                  </Select>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
        {match.message && <Notice tone="bad">{match.message}</Notice>}
        {missing.length > 0 && <Notice tone="warn">Still needed: {missing.map((f) => f.label).join(", ")}. If the file doesn&apos;t have it, add that column and choose the file again.</Notice>}
        <div className="flex gap-3">
          <Button type="submit" pending={match.pending} disabled={missing.length > 0}>Next</Button>
          <Button variant="ghost" onClick={() => setSource(undefined)}>Choose another file</Button>
        </div>
      </form>
    );
  }

  const undecided = Object.values(classes!).filter((v) => !v).length;
  return (
    <form method="post" onSubmit={save.onSubmit} className="grid content-start gap-5">
      {heading(preview!.classes.length ? "match the classes" : "check and import")}
      {preview!.classes.length > 0 && (
        <Table label="Classes in your file">
          <TableHeader><tr><TableHead>In your file</TableHead><TableHead numeric>Students</TableHead><TableHead>Goes to</TableHead></tr></TableHeader>
          <TableBody>
            {preview!.classes.map((c) => (
              <TableRow key={c.value}>
                <TableCell className="font-medium">{c.value}</TableCell>
                <TableCell numeric>{c.students}</TableCell>
                <TableCell className="w-60">
                  <Select aria-label={`${c.value} goes to`} value={classes![c.value]} onChange={(e) => setClasses({ ...classes, [c.value]: e.target.value })} className="min-w-44 font-semibold">
                    <option value="" disabled>Choose</option>
                    {preview!.sections.map((s) => <option key={s.id} value={s.id}>{className(s.name)}</option>)}
                    <option value={unplaced}>Add without a class</option>
                  </Select>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
      <div className="grid gap-2">
        <p className="font-medium">{people.toLocaleString("en-IN")} {people === 1 ? "person" : "people"} will be added.</p>
        {skipped.length > 0 && (
          <p className="flex flex-wrap items-center gap-2"><span>These columns will not be imported:</span>{skipped.map((c, i) => <Tag key={i} tone="warn">{c.heading || "(no heading)"}</Tag>)}</p>
        )}
      </div>
      {save.message && <Notice tone="bad">{save.message}</Notice>}
      <div className="flex gap-3">
        <Button type="submit" pending={save.pending} disabled={undecided > 0}>{undecided ? `Choose ${undecided} more` : "Import"}</Button>
        <Button variant="ghost" onClick={() => setClasses(undefined)}>Back to columns</Button>
      </div>
    </form>
  );
}

function Problems({ errors }: { errors: Schemas["RowError"][] }) {
  return (
    <section className="grid gap-4">
      <Notice tone="bad">Nothing was added. Fix {errors.length === 1 ? "this problem" : `these ${errors.length} problems`} in the file, then choose it again. Your matching is saved.</Notice>
      <Table label="Problems in the file" className="max-w-3xl">
        <TableHeader><tr><TableHead numeric>Line</TableHead><TableHead>Problem</TableHead></tr></TableHeader>
        <TableBody>
          {errors.slice(0, 200).map((e, i) => <TableRow key={i}><TableCell numeric>{e.line}</TableCell><TableCell className="w-full">{e.message}</TableCell></TableRow>)}
        </TableBody>
      </Table>
      {errors.length > 200 && <p className="text-ink-soft">Showing the first 200.</p>}
    </section>
  );
}
