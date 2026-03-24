"use client";

import { useRouter } from "next/navigation";
import { ApplicantFields } from "@/components/admissions";
import { SendForm } from "@/components/send-form";
import type { Schemas } from "@/lib/api";
import { className } from "@/lib/format";

export function AdmissionForm({ code, school, classes }: { code: string; school: string; classes: Schemas["AdmissionClass"][] }) {
  const router = useRouter();
  return (
    <SendForm path={`/schools/${code}/admissions`} submit="Send application" booleans={["agreed"]} onSaved={(a) => router.push(`/s/${code}/application?sent=${(a as Schemas["AdmissionSent"]).number}`)} size="lg" className="grid gap-5">
      <ApplicantFields classes={classes.map((c) => ({ value: c.id, label: className(c.name) }))} />
      <label className="col-span-full flex cursor-pointer items-start gap-3 rounded-md border px-4 py-3">
        <input type="checkbox" name="agreed" required className="mt-0.5 size-5 shrink-0 accent-school" />
        <span>I am this child&apos;s parent or guardian. {school} may keep these details to decide on this application.</span>
      </label>
    </SendForm>
  );
}
