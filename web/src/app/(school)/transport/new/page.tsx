import type { Metadata } from "next";
import { RouteForm } from "@/components/facilities";
import { PageHeader, Panel } from "@/components/ui/page";

export const metadata: Metadata = { title: "Add a route" };

export default function Page() {
  return (
    <div className="max-w-3xl">
      <PageHeader title="Add a route">One bus and the stops it makes.</PageHeader>
      <Panel><RouteForm /></Panel>
    </div>
  );
}
