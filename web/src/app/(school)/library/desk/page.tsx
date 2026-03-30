import type { Metadata } from "next";
import Link from "next/link";
import { LendForm, ReturnForm } from "@/components/library";
import { SendForm, TextField } from "@/components/send-form";
import { PageHeader, Panel } from "@/components/ui/page";
import type { Schemas } from "@/lib/api";
import { getSchool, read } from "@/lib/server";
import { LibraryTabs } from "../tabs";

export const metadata: Metadata = { title: "Lend and return" };

export default async function Page() {
  const { can } = await getSchool();
  const [rules, late] = await Promise.all([read<Schemas["LibraryRules"]>("/library/rules"), read<Schemas["LoanPage"]>("/loans?show=overdue")]);
  return (
    <>
      <PageHeader title="Library">
        {late.total > 0 ? <>{late.total} {late.total === 1 ? "book is" : "books are"} overdue. <Link href="/library/loans?show=overdue" className="text-ink underline">See who has them</Link>.</> : "No books are overdue."}
      </PageHeader>
      <LibraryTabs current="/library/desk" can={can} />
      <div className="grid items-start gap-5 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
        <Panel title="Lend a book"><LendForm max={rules.max} /></Panel>
        <div className="grid gap-5">
          <Panel title="Take a book back"><ReturnForm /></Panel>
          <Panel title="Rules" note={`A loan lasts ${rules.days} ${rules.days === 1 ? "day" : "days"}. A student may have ${rules.max} ${rules.max === 1 ? "book" : "books"} at once.`}>
            <details>
              <summary className="disclose">Change the rules</summary>
              <SendForm method="PUT" path="/library/rules" submit="Save rules" done="Saved. Books already lent keep their date." numbers={["days", "max"]} className="mt-4 grid gap-4">
                <TextField name="days" label="Days a loan lasts" type="number" required min={1} max={180} defaultValue={rules.days} />
                <TextField name="max" label="Books a student may have" type="number" required min={1} max={50} defaultValue={rules.max} />
              </SendForm>
            </details>
          </Panel>
        </div>
      </div>
    </>
  );
}
