import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { Entry } from "@/components/entry";
import { getAdmissions, getLook } from "@/lib/server";
import { AdmissionForm } from "./form";

export const metadata: Metadata = { title: "Apply for a place" };

export default async function Page({ params }: PageProps<"/s/[code]/apply">) {
  const { code } = await params;
  const school = await getLook(code);
  if (!school) notFound();
  const open = await getAdmissions(code);
  return (
    <Entry title={open.year ? `Apply for ${open.year}` : "Admissions are closed"} intro={open.year ? "It takes about five minutes. The school will contact you about the next step." : `${school.name} isn't taking applications here now. Contact the school office to ask when they open.`} school={school}>
      {open.year && <AdmissionForm code={code} school={school.name} classes={open.classes} />}
      <p className="mt-8 border-t pt-6 text-ink-soft">Applied already? <Link href={`/s/${code}/application`} className="text-ink underline">See how it is going</Link></p>
    </Entry>
  );
}
