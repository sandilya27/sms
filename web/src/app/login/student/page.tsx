import type { Metadata } from "next";
import Link from "next/link";
import { Entry } from "@/components/entry";
import { getLook } from "@/lib/server";
import { StudentLoginForm } from "./form";

export const metadata: Metadata = { title: "Student sign-in" };

export default async function Page({ searchParams }: PageProps<"/login/student">) {
  const asked = (await searchParams).school;
  const code = typeof asked === "string" ? asked : "";
  const school = code ? await getLook(code) : null;
  return (
    <Entry title="Student sign-in" school={school ?? undefined}>
      <StudentLoginForm school={school ? code : undefined} />
      <p className="mt-8 border-t pt-6 text-ink-soft">Forgot your password? Ask your school for a new one. <Link href={school ? `/s/${encodeURIComponent(code)}` : "/login"} className="text-ink underline">Sign in with an email instead</Link></p>
    </Entry>
  );
}
