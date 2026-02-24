import type { Metadata } from "next";
import { ImportForm } from "@/components/import-form";
import { PageHeader } from "@/components/ui/page";
import type { Schemas } from "@/lib/api";
import { currentYear } from "@/lib/format";
import { read } from "@/lib/server";

export const metadata: Metadata = { title: "Import students" };

export default async function Page() {
  const years = await read<Schemas["AcademicYear"][]>("/academic-years");
  return (
    <>
      <PageHeader title="Import students">Bring a list from a spreadsheet or your old software. If anything in the file is wrong, nothing is saved and you see every problem.</PageHeader>
      <div className="grid gap-12 xl:grid-cols-[minmax(0,1fr)_20rem]">
        <ImportForm key="students" path="/students/import" list="/students" years={years} currentYear={currentYear(years)?.id} />
        <section>
          <h2 className="border-b-2 border-ink pb-2 text-lg font-semibold">What the file needs</h2>
          <p className="border-b border-rule py-3">Headings on the first line, then one student on each line. The headings can have any names: you match them in the next step. <a href="/students.csv" download className="font-semibold underline">Download an example</a></p>
          <dl>
            {[
              ["Always needed", "Admission no, Name, Date of birth, Gender, Admitted on"],
              ["If you want to place them", "Class and section, together or in two columns"],
              ["If you want to add parents", "Name, phone and email of the father, mother or another guardian. One family phone can serve both parents"],
              ["Optional", "Address"],
              ["Dates", "Day first, such as 25/06/2016"],
              ["Brothers and sisters", "With the same parent name and phone, they share one parent record. Without a phone they stay separate"],
            ].map(([k, v]) => <div key={k} className="border-b border-rule py-3"><dt className="font-semibold">{k}</dt><dd className="text-ink-soft">{v}</dd></div>)}
          </dl>
        </section>
      </div>
    </>
  );
}
