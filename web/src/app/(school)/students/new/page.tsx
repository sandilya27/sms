import type { Metadata } from "next";
import { SelectField, SendForm } from "@/components/send-form";
import { PageHeader, Panel } from "@/components/ui/page";
import { openSections, StudentFields } from "../fields";

export const metadata: Metadata = { title: "Add a student" };

export default async function Page() {
  const sections = await openSections();
  return (
    <>
      <PageHeader title="Add a student">You can add their guardians on the next page.</PageHeader>
      <Panel className="max-w-4xl"><SendForm path="/students" extra={{ leftOn: "" }} optional={["sectionId"]} submit="Add student" goTo="/students/:id" className="grid gap-x-6 gap-y-5 sm:grid-cols-2">
        <StudentFields />
        <SelectField name="sectionId" label="Class" empty="Decide later" options={sections} />
        <span className="hidden sm:block" />
      </SendForm></Panel>
    </>
  );
}
