"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { Button, buttonVariants } from "@/components/ui/button";
import { Field } from "@/components/ui/field";
import { Input, Select } from "@/components/ui/input";
import { Notice } from "@/components/ui/status";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { ApiError, type Schemas, send } from "@/lib/api";
import { useSubmit } from "@/lib/use-submit";

export function ImportForm({ path, list, years, currentYear }: { path: string; list: string; years?: Schemas["AcademicYear"][]; currentYear?: string }) {
  const router = useRouter();
  const [result, setResult] = useState<Schemas["ImportResult"]>();
  const { onSubmit, pending, message } = useSubmit(async ({ yearId }, form) => {
    setResult(undefined);
    const file = (form.elements.namedItem("file") as HTMLInputElement).files![0];
    if (file.size > 800_000) throw new ApiError(0, "This file is too large. Split it and import each part.");
    setResult(await send("POST", path, { csv: await file.text(), ...(years && { yearId }) }));
    form.reset(); // so choosing the corrected file under the same name is noticed
    router.refresh();
  });
  const errors = result?.errors ?? [];
  return (
    <div className="grid gap-6">
      {result && result.added > 0 && (
        <Notice tone="good">{result.added} {result.added === 1 ? "person" : "people"} added. <Link href={list} className="underline">See the list</Link></Notice>
      )}
      <form method="post" onSubmit={onSubmit} className="grid max-w-sm gap-4">
        {message && <Notice tone="bad">{message}</Notice>}
        {years && (
          <Field label="Year for the class and section">
            <Select name="yearId" required defaultValue={currentYear}>{years.map((y) => <option key={y.id} value={y.id}>{y.name}</option>)}</Select>
          </Field>
        )}
        <Field label="CSV file" hint="Up to 2,000 people. In Excel, choose Save as, then CSV UTF-8.">
          <Input name="file" type="file" accept=".csv,text/csv" required className="py-1.5" />
        </Field>
        <div className="flex gap-3">
          <Button type="submit" pending={pending}>Import</Button>
          <Link href={list} className={buttonVariants({ variant: "ghost" })}>Cancel</Link>
        </div>
      </form>
      {errors.length > 0 && (
        <section className="grid gap-4">
          <Notice tone="bad">Nothing was added. Fix {errors.length === 1 ? "this problem" : `these ${errors.length} problems`} in the file, then import it again.</Notice>
          <Table label="Problems in the file" className="max-w-3xl">
            <TableHeader><tr><TableHead numeric>Line</TableHead><TableHead>Problem</TableHead></tr></TableHeader>
            <TableBody>
              {errors.slice(0, 200).map((e, i) => <TableRow key={i}><TableCell numeric>{e.line}</TableCell><TableCell className="w-full">{e.message}</TableCell></TableRow>)}
            </TableBody>
          </Table>
          {errors.length > 200 && <p className="text-ink-soft">Showing the first 200.</p>}
        </section>
      )}
    </div>
  );
}
