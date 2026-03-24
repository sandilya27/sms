"use client";

import { SendForm, TextArea, TextField } from "@/components/send-form";

/** Moves an application to its next step. Interview times are typed and kept in Indian time. */
export function Move({ id, status, submit, emails, today }: { id: string; status: "interview" | "waitlist" | "offered" | "rejected" | "withdrawn"; submit: string; emails: boolean; today: string }) {
  return (
    <SendForm path={`/admissions/${id}/status`} extra={{ status }} submit={submit} optional={["message", "note"]} className="mt-3 mb-2 grid gap-4"
      toBody={(v) => (v.interviewAt ? { ...v, interviewAt: `${v.interviewAt}:00+05:30` } : v)}>
      {status === "interview" && <TextField name="interviewAt" label="Day and time" type="datetime-local" required min={`${today}T00:00`} />}
      {status === "offered" && <TextField name="offerUntil" label="Accept by" type="date" required min={today} />}
      {status !== "withdrawn" && <TextArea name="message" label="Message to the family" hint={emails ? "Optional. We email it with the news" : "Optional. They gave no email, so call them too"} rows={3} maxLength={500} className="min-h-20" />}
      <TextArea name="note" label="Note for the school" hint="Optional. The family never sees it" rows={3} maxLength={500} className="min-h-20" />
    </SendForm>
  );
}
