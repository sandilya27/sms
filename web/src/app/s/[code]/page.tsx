import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { LoginForm } from "@/app/login/form";
import { Entry } from "@/components/entry";
import { getLook } from "@/lib/server";

export async function generateMetadata({ params }: PageProps<"/s/[code]">): Promise<Metadata> {
  return { title: (await getLook((await params).code))?.name ?? "Sign in" };
}

/** A school's own sign-in page. */
export default async function Page({ params }: PageProps<"/s/[code]">) {
  const { code } = await params;
  const school = await getLook(code);
  if (!school) notFound();
  return (
    <Entry title="Sign in" school={school}>
      <LoginForm />
      <p className="mt-8 border-t pt-6 text-ink-soft">Student without an email? <Link href={`/login/student?school=${encodeURIComponent(code)}`} className="text-ink underline">Use your admission number</Link></p>
    </Entry>
  );
}
