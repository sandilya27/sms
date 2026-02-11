"use client";

import Link from "next/link";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Field } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Notice } from "@/components/ui/status";
import { send } from "@/lib/api";
import { useSubmit } from "@/lib/use-submit";

export function ForgotForm() {
  const [sentTo, setSentTo] = useState("");
  const { onSubmit, pending, message, fields } = useSubmit(async ({ email }) => {
    await send("POST", "/auth/reset-requests", { email });
    setSentTo(email);
  });
  if (sentTo) {
    return (
      <div className="grid gap-5">
        <Notice tone="good">If {sentTo} has an account, a link is on its way. It expires in 30 minutes.</Notice>
        <Link href="/login" className="underline hover:decoration-2">Back to sign in</Link>
      </div>
    );
  }
  return (
    <form method="post" onSubmit={onSubmit} className="grid gap-5">
      {message && <Notice tone="bad">{message}</Notice>}
      <Field label="Email" error={fields.email}>
        <Input name="email" type="email" autoComplete="username" required maxLength={254} />
      </Field>
      <div className="flex items-center justify-between">
        <Button type="submit" size="lg" pending={pending}>Send link</Button>
        <Link href="/login" className="underline hover:decoration-2">Back to sign in</Link>
      </div>
    </form>
  );
}
