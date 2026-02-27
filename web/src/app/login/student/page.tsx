import type { Metadata } from "next";
import Link from "next/link";
import { Entry } from "@/components/entry";
import { StudentLoginForm } from "./form";

export const metadata: Metadata = { title: "Student sign-in" };

export default function Page() {
  return (
    <Entry title="Student sign-in">
      <StudentLoginForm />
      <p className="mt-10 text-ink-soft">Forgot your password? Ask your school for a new one. <Link href="/login" className="text-ink underline">Sign in with an email instead</Link></p>
    </Entry>
  );
}
