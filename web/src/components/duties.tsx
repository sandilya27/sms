"use client";

import { SendForm } from "@/components/send-form";
import type { Schemas } from "@/lib/api";
import { duties } from "@/lib/roles";


/** Lets someone on the staff run parts of the school besides what their role allows. */
export function DutiesForm({ member }: { member: Schemas["Member"] }) {
  return (
    <SendForm method="PUT" path={`/members/${member.id}/duties`} submit="Save" done="Saved." toBody={(v) => ({ duties: duties.map(([d]) => d).filter((d) => v[d]) })} className="mt-2 grid gap-2">
      {duties.map(([d, name]) => (
        <label key={d} className="flex min-h-8 cursor-pointer items-center gap-2 pointer-coarse:min-h-11"><input type="checkbox" name={d} defaultChecked={member.duties.includes(d)} className="size-4.5 accent-school" />{name}</label>
      ))}
    </SendForm>
  );
}
