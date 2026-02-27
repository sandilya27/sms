"use client";

import { useRouter } from "next/navigation";
import { createContext, useContext, useState } from "react";
import { Button } from "@/components/ui/button";
import { Field } from "@/components/ui/field";
import { Input, Select, Textarea } from "@/components/ui/input";
import { Notice } from "@/components/ui/status";
import { send } from "@/lib/api";
import { useSubmit } from "@/lib/use-submit";

const Errors = createContext<Record<string, string>>({});

/** A form that sends its fields to the API as JSON, then refreshes the page. */
export function SendForm({ method = "POST", path, submit, done, goTo, extra, numbers = [], booleans = [], optional = [], keep = method === "PUT", size, className = "grid max-w-sm content-start gap-4", children }: {
  method?: "POST" | "PUT";
  path: string;
  submit: string;
  /** Shown after saving. */
  done?: string;
  /** Page to open after saving. ":id" becomes the new record's id. */
  goTo?: string;
  /** Values sent along with the fields. */
  extra?: Record<string, unknown>;
  /** Fields the API expects as numbers. */
  numbers?: string[];
  /** Checkboxes. */
  booleans?: string[];
  /** Fields left out when empty. */
  optional?: string[];
  /** Keep what was typed after saving. */
  keep?: boolean;
  size?: "lg";
  className?: string;
  children?: React.ReactNode;
}) {
  const router = useRouter();
  const [saved, setSaved] = useState(false);
  const { onSubmit, pending, message, fields } = useSubmit(async (values, form) => {
    setSaved(false);
    const body: Record<string, unknown> = { ...extra, ...values };
    for (const n of numbers) body[n] = Number(body[n]);
    for (const b of booleans) body[b] = body[b] === "on";
    for (const o of optional) if (!body[o]) delete body[o];
    const created = await send<{ id?: string } | undefined>(method, path, body);
    if (goTo) router.push(goTo.replace(":id", created?.id ?? ""));
    else if (!keep) form.reset();
    setSaved(true);
    router.refresh();
  });
  return (
    <form method="post" onSubmit={onSubmit} className={className}>
      {message && <Notice tone="bad" className="col-span-full">{message}</Notice>}
      {saved && done && !message && !pending && <Notice tone="good" className="col-span-full">{done}</Notice>}
      <Errors value={fields}>{children}</Errors>
      <Button type="submit" pending={pending} size={size} className="justify-self-start">{submit}</Button>
    </form>
  );
}

type Shared = { name: string; label: string; hint?: string };

export function TextField({ label, hint, ...input }: Shared & React.ComponentProps<"input">) {
  return <Field label={label} hint={hint} error={useContext(Errors)[input.name]}><Input {...input} /></Field>;
}

export function TextArea({ label, hint, ...area }: Shared & React.ComponentProps<"textarea">) {
  return <Field label={label} hint={hint} error={useContext(Errors)[area.name]}><Textarea {...area} /></Field>;
}

export function SelectField({ label, hint, options, empty, ...select }: Shared & React.ComponentProps<"select"> & {
  options: { value: string; label: string }[];
  /** The first choice, meaning nothing is chosen. */
  empty?: string;
}) {
  return (
    <Field label={label} hint={hint} error={useContext(Errors)[select.name]}>
      <Select {...select}>
        {empty !== undefined && <option value="">{empty}</option>}
        {options.map((o) => <option key={o.value} value={o.value}>{o.label}</option>)}
      </Select>
    </Field>
  );
}
