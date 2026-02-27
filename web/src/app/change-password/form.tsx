"use client";

import { SendForm, TextField } from "@/components/send-form";

export function ChangePasswordForm({ first }: { first: boolean }) {
  return (
    <SendForm method="PUT" path="/auth/my-password" submit="Save password" done="Your password has been changed. Other devices are signed out." goTo={first ? "/home" : undefined} keep={false} size="lg" className="grid gap-5">
      <TextField name="current" label={first ? "Password from your school" : "Current password"} type="password" autoComplete="current-password" required maxLength={128} />
      <TextField name="password" label="New password" hint="At least 10 characters. A few unrelated words work well." type="password" autoComplete="new-password" required minLength={10} maxLength={128} />
    </SendForm>
  );
}
