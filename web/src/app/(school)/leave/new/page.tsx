import type { Metadata } from "next";
import { SelectField, SendForm, TextArea, TextField } from "@/components/send-form";
import { PageHeader, Panel } from "@/components/ui/page";
import type { Schemas } from "@/lib/api";
import { leaveKinds, today } from "@/lib/format";
import { read } from "@/lib/server";

export const metadata: Metadata = { title: "Ask for leave" };

export default async function Page({ searchParams }: PageProps<"/leave/new">) {
  const { student, employee } = (await searchParams) as Record<string, string | undefined>;
  const person = student ? await read<Schemas["Student"]>(`/students/${student}`) : employee ? await read<Schemas["Employee"]>(`/employees/${employee}`) : null;
  return (
    <>
      <PageHeader title="Ask for leave">{person ? `For ${person.name}.` : "For yourself."}</PageHeader>
      <Panel className="max-w-xl"><SendForm path="/leave" extra={{ studentId: student, employeeId: employee }} submit="Send request" goTo="/leave" className="grid gap-5">
        <SelectField name="kind" label="Kind of leave" options={leaveKinds} />
        <TextField name="fromDate" label="First day" type="date" required defaultValue={today()} />
        <TextField name="toDate" label="Last day" type="date" required defaultValue={today()} />
        <TextArea name="reason" label="Reason" required maxLength={500} />
      </SendForm></Panel>
    </>
  );
}
