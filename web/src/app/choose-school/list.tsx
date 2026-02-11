"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { Tie } from "@/components/ui/colours";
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
      <ul className="border-t-2 border-ink">
        {schools.map((s) => (
          <li key={s.id} className="border-b border-rule">
            <button onClick={() => open(s.id)} className="flex min-h-16 w-full cursor-pointer items-center gap-4 text-left hover:bg-wash">
              <Tie colours={s.colours} />
              <span className="py-3">
                <span className="block text-base font-semibold">{s.name}</span>
                <span className="text-ink-soft">{roleNames(s.roles)}</span>
              </span>
            </button>
          </li>
        ))}
      </ul>
    </>
  );
}
