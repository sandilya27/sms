import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { Entry } from "@/components/entry";
import { getLook } from "@/lib/server";
import { ProgressForm } from "./form";

export const metadata: Metadata = { title: "Your application" };

export default async function Page({ params, searchParams }: PageProps<"/s/[code]/application">) {
  const { code } = await params;
  const school = await getLook(code);
  if (!school) notFound();
  const asked = String((await searchParams).sent ?? ""), sent = /^APP-\d{5,}$/.test(asked) ? asked : "";
  return (
    <Entry title={sent ? "Application sent" : "Your application"} intro={sent ? `Thank you. ${school.name} has it and will contact you.` : "Use the number you were given when you applied."} school={school}>
      {sent && (
        <div className="mb-8 rounded-md bg-school-wash px-5 py-4 text-base">
          <p>Your application number</p>
          <p className="text-3xl font-semibold tracking-[-0.03em]">{sent}</p>
          <p className="mt-2">Write it down or take a picture. With your mobile number, it shows you here how the application is going.</p>
        </div>
      )}
      <ProgressForm code={code} number={sent} />
      {!sent && <p className="mt-8 border-t pt-6 text-ink-soft">Not applied yet? <Link href={`/s/${code}/apply`} className="text-ink underline">Apply for a place</Link></p>}
    </Entry>
  );
}
