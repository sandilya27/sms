import type { Metadata } from "next";
import Link from "next/link";
import { Entry } from "@/components/entry";
import { LoginForm } from "./form";

export const metadata: Metadata = { title: "Sign in" };

export default function Page() {
  return (
    <Entry title="Sign in to your school">
      <LoginForm />
      <p className="mt-8 border-t pt-6 text-ink-soft">Student without an email? <Link href="/login/student" className="text-ink underline">Use your admission number</Link></p>
      <p className="mt-2 text-ink-soft">New here? <Link href="/apply" className="text-ink underline">Apply for your school</Link></p>
    </Entry>
  );
}
