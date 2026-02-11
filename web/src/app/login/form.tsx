"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { Button } from "@/components/ui/button";
import { Field } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Notice } from "@/components/ui/status";
import { send } from "@/lib/api";
import { useSubmit } from "@/lib/use-submit";

export function LoginForm() {
  const router = useRouter();
  const { onSubmit, pending, message, fields } = useSubmit(async ({ email, password }) => {
    await send("POST", "/auth/login", { email, password });
    router.replace("/home");
    router.refresh();
  });
  return (
    <form method="post" onSubmit={onSubmit} className="grid gap-5">
      {message && <Notice tone="bad">{message}</Notice>}
      <Field label="Email" error={fields.email}>
        <Input name="email" type="email" autoComplete="username" required maxLength={254} />
      </Field>
      <Field label="Password" error={fields.password}>
        <Input name="password" type="password" autoComplete="current-password" required maxLength={128} />
      </Field>
      <div className="flex items-center justify-between">
        <Button type="submit" size="lg" pending={pending}>Sign in</Button>
        <Link href="/forgot-password" className="underline hover:decoration-2">Forgot password?</Link>
      </div>
    </form>
  );
}
