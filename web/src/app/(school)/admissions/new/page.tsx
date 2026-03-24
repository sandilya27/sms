import type { Metadata } from "next";
import { ApplicantFields } from "@/components/admissions";
import { SendForm } from "@/components/send-form";
import { PageHeader, Panel } from "@/components/ui/page";
import type { Schemas } from "@/lib/api";
import { className, currentYear } from "@/lib/format";
import { read } from "@/lib/server";

export const metadata: Metadata = { title: "Add an application" };

export default async function Page({ searchParams }: PageProps<"/admissions/new">) {
  const asked = (await searchParams).year;
  const [years, classes] = await Promise.all([read<Schemas["AcademicYear"][]>("/academic-years"), read<Schemas["Named"][]>("/classes")]);
  const year = years.find((y) => y.id === asked) ?? currentYear(years);
  return (
    <>
      <PageHeader title="Add an application">{`For ${year.name}, from a paper form or a phone call.`}</PageHeader>
      <Panel className="max-w-3xl">
        <SendForm path="/admissions" extra={{ yearId: year.id }} submit="Add application" goTo="/admissions/:id" className="grid gap-x-6 gap-y-5 sm:grid-cols-2">
          <ApplicantFields classes={classes.map((c) => ({ value: c.id, label: className(c.name) }))} />
        </SendForm>
      </Panel>
    </>
  );
}
