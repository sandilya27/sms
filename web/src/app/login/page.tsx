import type { Metadata } from "next";
import Link from "next/link";
import { Entry } from "@/components/entry";
import { LoginForm } from "./form";

export const metadata: Metadata = { title: "Sign in" };

export default function Page() {
  return (
    <Entry title="Sign in to your school">
      <LoginForm />
      <p className="mt-10 text-ink-soft">New here? <Link href="/apply" className="text-ink underline">Apply for your school</Link></p>
    </Entry>
  );
}
