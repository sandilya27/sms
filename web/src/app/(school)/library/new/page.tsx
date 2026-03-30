import type { Metadata } from "next";
import { NewBook } from "@/components/library";
import { PageHeader, Panel } from "@/components/ui/page";

export const metadata: Metadata = { title: "Add a book" };

export default function Page() {
  return (
    <div className="max-w-3xl">
      <PageHeader title="Add a book">One title, with as many copies as the school has.</PageHeader>
      <Panel><NewBook /></Panel>
    </div>
  );
}
