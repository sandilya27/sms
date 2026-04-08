"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { Entry } from "@/components/entry";
import { Button, buttonVariants } from "@/components/ui/button";
import { Field } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Notice } from "@/components/ui/status";
import { type Schemas, send } from "@/lib/api";
import { roleNames } from "@/lib/roles";
import { useSubmit } from "@/lib/use-submit";

const token = () => decodeURIComponent(location.hash.slice(1));

export function Invitation() {
  const [info, setInfo] = useState<Schemas["InvitationInfo"]>();
  const [failed, setFailed] = useState("");
  const [done, setDone] = useState(false);
  useEffect(() => {
    send<Schemas["InvitationInfo"]>("POST", "/auth/invitation", { token: token() || "missing" }).then(setInfo, (e: Error) => setFailed(e.message));
  }, []);
  const { onSubmit, pending, message, fields } = useSubmit(async ({ name, password }) => {
    await send("POST", "/auth/invitation/accept", { token: token(), name, password });
    setDone(true);
  });

  if (failed) {
    return <Entry title="This link doesn't work"><Notice tone="bad">{failed}</Notice><Link href="/login" className="mt-6 inline-block underline">Go to sign in</Link></Entry>;
  }
  if (!info) return <Entry title="Opening your invitation"><p role="status" className="text-ink-soft">One moment.</p></Entry>;
  const school = { ...info, name: info.school };
  if (done) {
    return (
      <Entry school={school} title="You're in" intro={`${info.email} can now sign in to ${info.school}.`}>
        <Link href="/login" className={buttonVariants({ size: "lg" })}>Sign in</Link>
      </Entry>
    );
  }
  return (
    <Entry school={school} title={`Join ${info.school}`} intro={`You are invited as ${roleNames([info.role])}, using ${info.email}.`}>
      <form method="post" onSubmit={onSubmit} className="grid gap-5">
        {(info.takeover || info.handsOver) && <Notice tone="warn">{info.takeover ? "When you accept, you become the only School Admin. Everyone who is one now stops being one." : `When you accept, you take over from ${info.handsOver}, whose School Admin role ends.`}</Notice>}
        {message && <Notice tone="bad">{message}</Notice>}
        {info.hasAccount ? (
          <p>You already have an account with this email, so your password stays the same.</p>
        ) : (
          <>
            <Field label="Your name" error={fields.name}><Input name="name" autoComplete="name" required maxLength={120} /></Field>
            <Field label="Choose a password" hint="At least 10 characters. A few unrelated words work well." error={fields.password}>
              <Input name="password" type="password" autoComplete="new-password" required minLength={10} maxLength={128} />
            </Field>
          </>
        )}
        <Button type="submit" size="lg" pending={pending}>Accept invitation</Button>
      </form>
    </Entry>
  );
}
