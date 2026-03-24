import type { Metadata } from "next";
import { PayrollTabs } from "@/components/payroll";
import { PageHeader } from "@/components/ui/page";
import type { Schemas } from "@/lib/api";
import { getSchool, read } from "@/lib/server";
import { PayslipList } from "./list";

export const metadata: Metadata = { title: "My payslips" };

export default async function Page() {
  const { can } = await getSchool();
  const slips = await read<Schemas["PayslipSummary"][]>("/payslips");
  return (
    <>
      <PageHeader title="My payslips">Only you and the people who run payroll can see these.</PageHeader>
      {can("payroll:report") && <PayrollTabs current="/payslips" />}
      <PayslipList slips={slips} />
    </>
  );
}
