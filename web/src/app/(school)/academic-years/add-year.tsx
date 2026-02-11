"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Field } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Notice } from "@/components/ui/status";
import { send } from "@/lib/api";
import { useSubmit } from "@/lib/use-submit";

export function AddYear() {
  const router = useRouter();
  const [added, setAdded] = useState("");
  const { onSubmit, pending, message, fields } = useSubmit(async ({ name, startsOn, endsOn }, form) => {
    setAdded("");
    await send("POST", "/academic-years", { name, startsOn, endsOn });
    setAdded(name);
    form.reset();
    router.refresh();
  });
  return (
    <form method="post" onSubmit={onSubmit} className="grid max-w-sm content-start gap-4">
      <h2 className="text-lg font-semibold">Add a year</h2>
      {message && <Notice tone="bad">{message}</Notice>}
      {added && !message && <Notice tone="good">{added} added.</Notice>}
      <Field label="Name" hint="For example, 2026–27" error={fields.name}>
        <Input name="name" required maxLength={40} />
      </Field>
      <Field label="Starts on" error={fields.startsOn}>
        <Input name="startsOn" type="date" required />
      </Field>
      <Field label="Ends on" error={fields.endsOn}>
        <Input name="endsOn" type="date" required />
      </Field>
      <Button type="submit" pending={pending} className="justify-self-start">Add year</Button>
    </form>
  );
}
