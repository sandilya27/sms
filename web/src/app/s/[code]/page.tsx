import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { LoginForm } from "@/app/login/form";
import { Entry } from "@/components/entry";
import { getAdmissions, getLook } from "@/lib/server";

export async function generateMetadata({ params }: PageProps<"/s/[code]">): Promise<Metadata> {
  return { title: (await getLook((await params).code))?.name ?? "Sign in" };
}

/** A school's own sign-in page. */
export default async function Page({ params }: PageProps<"/s/[code]">) {
  const { code } = await params;
  const school = await getLook(code);
  if (!school) notFound();
  const { year } = await getAdmissions(code);
  return (
    <Entry title="Sign in" school={school}>
      <LoginForm />
      <p className="mt-8 border-t pt-6 text-ink-soft">Student without an email? <Link href={`/login/student?school=${encodeURIComponent(code)}`} className="text-ink underline">Use your admission number</Link></p>
      {year && <p className="mt-3 text-ink-soft">New to the school? <Link href={`/s/${encodeURIComponent(code)}/apply`} className="text-ink underline">Apply for a place in {year}</Link></p>}
    </Entry>
  );
}
