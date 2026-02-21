import type { Metadata } from "next";
import Link from "next/link";
import { Entry } from "@/components/entry";
import { ApplyForm } from "./form";

export const metadata: Metadata = { title: "Apply for your school" };

export default function Page() {
  return (
    <Entry title="Apply for your school" intro="We check every application. Once yours is approved, we email a link to set up your account.">
      <ApplyForm />
      <p className="mt-6"><Link href="/login" className="underline hover:decoration-2">Already have an account? Sign in</Link></p>
    </Entry>
  );
}
