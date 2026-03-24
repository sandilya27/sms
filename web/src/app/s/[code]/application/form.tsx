"use client";

import { useState } from "react";
import { AdmissionState } from "@/components/admissions";
import { SendForm, TextField } from "@/components/send-form";
import type { Schemas } from "@/lib/api";
import { className, showDate, showWhen } from "@/lib/format";

type Progress = Schemas["AdmissionProgress"];

const news = (a: Progress) => ({
  new: "The school has your application and will look at it soon.",
  review: "The school is looking at your application.",
  interview: `Please come and meet the school on ${a.interviewAt ? showWhen(a.interviewAt) : "the day they gave you"}.`,
  waitlist: "All the seats are taken for now. The school will contact you if one becomes free.",
  offered: `The school is offering a place. Accept it at the school office by ${showDate(a.offerUntil)}.`,
  enrolled: "The child is enrolled. Welcome to the school.",
  rejected: "We are sorry. The school can't offer a place this time.",
  withdrawn: "This application is closed. Contact the school office if that is a mistake.",
})[a.status];

export function ProgressForm({ code, number }: { code: string; number: string }) {
  const [found, setFound] = useState<Progress>();
  return (
    <>
      <SendForm path={`/schools/${code}/admissions/progress`} submit="Show my application" onSaved={(a) => setFound(a as Progress)} keep size="lg" className="grid gap-5">
        <TextField name="number" label="Application number" defaultValue={number} autoCapitalize="characters" autoComplete="off" required maxLength={20} />
        <TextField name="phone" label="Mobile number" hint="The one on the application" type="tel" autoComplete="tel" required maxLength={20} />
      </SendForm>
      {found && (
        <section role="status" className="mt-8 rounded-lg border p-5 text-base">
          <div className="flex flex-wrap items-start justify-between gap-3">
            <div><h2 className="text-lg font-semibold">{found.name}</h2><p className="text-ink-soft">{className(found.class)} in {found.year}, {found.number}</p></div>
            <AdmissionState status={found.status} />
          </div>
          <p className="mt-4 font-medium">{news(found)}</p>
          {found.message && <p className="mt-2 break-words whitespace-pre-line">{found.message}</p>}
        </section>
      )}
    </>
  );
}
