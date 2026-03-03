"use client";

import { useRouter } from "next/navigation";
import { Button } from "@/components/ui/button";
import { Field } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Notice } from "@/components/ui/status";
import { send } from "@/lib/api";
import { useSubmit } from "@/lib/use-submit";

export function StudentLoginForm({ school }: { school?: string }) {
  const router = useRouter();
  const { onSubmit, pending, message, fields } = useSubmit(async (values) => {
    await send("POST", "/auth/student-login", values);
    router.replace("/home");
    router.refresh();
  });
  return (
    <form method="post" onSubmit={onSubmit} className="grid gap-5">
      {message && <Notice tone="bad">{message}</Notice>}
      <Field label="School code" hint="Printed on the slip from your school" error={fields.schoolCode}>
        <Input name="schoolCode" defaultValue={school} autoCapitalize="none" autoComplete="organization" required maxLength={30} />
      </Field>
      <Field label="Admission number" error={fields.admissionNo}>
        <Input name="admissionNo" autoComplete="username" required maxLength={40} />
      </Field>
      <Field label="Password" error={fields.password}>
        <Input name="password" type="password" autoComplete="current-password" required maxLength={128} />
      </Field>
      <Button type="submit" size="lg" pending={pending}>Sign in</Button>
    </form>
  );
}
