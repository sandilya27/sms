import type { Metadata } from "next";
import { SendForm } from "@/components/send-form";
import { PageHeader, Panel } from "@/components/ui/page";
import { StaffFields } from "../fields";

export const metadata: Metadata = { title: "Add a teacher or staff member" };

export default function Page() {
  return (
    <>
      <PageHeader title="Add a teacher or staff member">You can invite them to sign in on the next page.</PageHeader>
      <Panel className="max-w-4xl"><SendForm path="/employees" extra={{ leftOn: "" }} submit="Add person" goTo="/staff/:id" className="grid gap-x-6 gap-y-5 sm:grid-cols-2">
        <StaffFields /><span className="hidden sm:block" />
      </SendForm></Panel>
    </>
  );
}
