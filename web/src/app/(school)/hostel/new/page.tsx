import type { Metadata } from "next";
import { SendForm } from "@/components/send-form";
import { PageHeader, Panel } from "@/components/ui/page";
import { HostelFields } from "../fields";

export const metadata: Metadata = { title: "Add a hostel" };

export default function Page() {
  return (
    <div className="max-w-3xl">
      <PageHeader title="Add a hostel">You add its rooms next.</PageHeader>
      <Panel><SendForm path="/hostels" submit="Add hostel" goTo="/hostel/:id" className="grid gap-x-6 gap-y-5 sm:grid-cols-2"><HostelFields /></SendForm></Panel>
    </div>
  );
}
