import type { Metadata } from "next";
import Link from "next/link";
import { buttonVariants } from "@/components/ui/button";
import { PageHeader, Panel } from "@/components/ui/page";
import type { Schemas } from "@/lib/api";
import { read } from "@/lib/server";
import { GradesForm } from "./form";

export const metadata: Metadata = { title: "Grades and pass mark" };

export default async function Page() {
  const scale = await read<Schemas["Scale"]>("/grade-scale");
  return (
    <>
      <PageHeader title="Grades and pass mark" actions={<Link href="/exams" className={buttonVariants({ variant: "outline" })}>All exams</Link>}>
        Schools start with the CBSE bands. Changes apply to results published from now on.
      </PageHeader>
      <Panel className="max-w-xl"><GradesForm scale={scale} /></Panel>
    </>
  );
}
