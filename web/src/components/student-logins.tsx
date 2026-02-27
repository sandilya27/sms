"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Notice } from "@/components/ui/status";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { type Schemas, send } from "@/lib/api";

type Login = Schemas["StudentLogin"];

/** Makes sign-ins for students and shows the passwords once, ready to print. */
export function StudentLogins({ path, children }: { path: string; children: string }) {
  const router = useRouter();
  const [logins, setLogins] = useState<Login[]>();
  const [pending, setPending] = useState(false);
  const [error, setError] = useState("");
  async function make() {
    setPending(true);
    setError("");
    try {
      const made = await send<Login | Login[]>("POST", path);
      setLogins(Array.isArray(made) ? made : [made]);
      router.refresh();
    } catch (e) {
      setError((e as Error).message);
    }
    setPending(false);
  }
  return (
    <div className="grid justify-items-start gap-4">
      {error && <Notice tone="bad">{error}</Notice>}
      {logins?.length === 0 && <Notice tone="note">Every student here already has a sign-in.</Notice>}
      {logins && logins.length > 0 && (
        <>
          <Notice tone="warn">Print or copy these now. They are not shown again.</Notice>
          <div data-print className="w-full">
            <p className="mb-2">School code: <strong>{logins[0].schoolCode}</strong></p>
            <Table label="Student sign-ins">
              <TableHeader><tr><TableHead>Name</TableHead><TableHead>Admission no</TableHead><TableHead>First password</TableHead></tr></TableHeader>
              <TableBody>
                {logins.map((l) => <TableRow key={l.admissionNo}><TableCell className="font-semibold">{l.name}</TableCell><TableCell>{l.admissionNo}</TableCell><TableCell className="font-mono whitespace-nowrap">{l.password}</TableCell></TableRow>)}
              </TableBody>
            </Table>
          </div>
          <Button variant="outline" onClick={() => window.print()}>Print</Button>
        </>
      )}
      {!logins && <Button variant="outline" pending={pending} onClick={make}>{children}</Button>}
    </div>
  );
}
