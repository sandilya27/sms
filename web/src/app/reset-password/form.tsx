"use client";

import Link from "next/link";
import { useState } from "react";
import { Button, buttonVariants } from "@/components/ui/button";
import { Field } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Notice } from "@/components/ui/status";
import { ApiError, send } from "@/lib/api";
import { useSubmit } from "@/lib/use-submit";

export function ResetForm() {
  const [done, setDone] = useState(false);
  const { onSubmit, pending, message, fields } = useSubmit(async ({ password }) => {
    const token = decodeURIComponent(location.hash.slice(1));
    if (!token) throw new ApiError(0, "This link is incomplete. Open it again from the email, or request a new one.");
    await send("POST", "/auth/password", { token, password });
    setDone(true);
  });
  if (done) {
    return (
      <div className="grid justify-items-start gap-5">
        <Notice tone="good">Your password has been changed.</Notice>
        <Link href="/login" className={buttonVariants({ size: "lg" })}>Sign in</Link>
      </div>
    );
  }
  return (
    <form method="post" onSubmit={onSubmit} className="grid gap-5">
      {message && <Notice tone="bad">{message}</Notice>}
      <Field label="New password" hint="At least 10 characters. A few unrelated words work well." error={fields.password}>
        <Input name="password" type="password" autoComplete="new-password" required minLength={10} maxLength={128} />
      </Field>
      <div className="flex items-center justify-between">
        <Button type="submit" size="lg" pending={pending}>Save password</Button>
        <Link href="/forgot-password" className="underline hover:decoration-2">Request a new link</Link>
      </div>
    </form>
  );
}
