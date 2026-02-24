import type { Metadata } from "next";
import { ImportForm } from "@/components/import-form";
import { PageHeader } from "@/components/ui/page";

export const metadata: Metadata = { title: "Import staff" };

export default function Page() {
  return (
    <>
      <PageHeader title="Import teachers and staff">If anything in the file is wrong, nothing is saved and you see every problem.</PageHeader>
      <div className="grid gap-12 xl:grid-cols-[minmax(0,1fr)_20rem]">
        <ImportForm path="/employees/import" list="/staff" />
        <section>
          <h2 className="border-b-2 border-ink pb-2 text-lg font-semibold">What the file needs</h2>
          <p className="border-b border-rule py-3">Headings on the first line, then one person on each line. The headings can have any names: you match them in the next step. <a href="/staff.csv" download className="font-semibold underline">Download an example</a></p>
          <dl>
            {[
              ["Always needed", "Employee no, Name, Kind (Teacher or Staff), Joined on"],
              ["Optional", "Job title, Phone, Email"],
              ["Dates", "Day first, such as 25/06/2016"],
            ].map(([k, v]) => <div key={k} className="border-b border-rule py-3"><dt className="font-semibold">{k}</dt><dd className="text-ink-soft">{v}</dd></div>)}
          </dl>
        </section>
      </div>
    </>
  );
}
