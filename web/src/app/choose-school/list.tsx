"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { Crest } from "@/components/crest";
import { CaretRightIcon } from "@/components/icons";
import { Notice } from "@/components/ui/status";
import { send, type Schemas } from "@/lib/api";
import { roleNames } from "@/lib/roles";

export function SchoolList({ schools }: { schools: Schemas["MySchool"][] }) {
  const router = useRouter();
  const [failed, setFailed] = useState("");
  const open = (schoolId: string) =>
    send("PUT", "/auth/school", { schoolId }).then(
      () => { router.push("/home"); router.refresh(); },
      (e: Error) => setFailed(e.message),
    );
  return (
    <>
      {failed && <Notice tone="bad" className="mb-4">{failed}</Notice>}
      <ul className="grid gap-3">
        {schools.map((s) => (
          <li key={s.id}>
            <button onClick={() => open(s.id)} className="flex w-full cursor-pointer items-center gap-4 rounded-lg border bg-paper p-4 text-left transition-colors duration-150 hover:border-rule-strong hover:bg-wash">
              <Crest name={s.name} colours={s.colours} logo={s.logo} className="size-12" />
              <span className="flex-1">
                <span className="block text-base font-semibold">{s.name}</span>
                <span className="text-ink-soft">{roleNames(s.roles)}</span>
              </span>
              <CaretRightIcon aria-hidden className="size-4 text-ink-soft" />
            </button>
          </li>
        ))}
      </ul>
    </>
  );
}
