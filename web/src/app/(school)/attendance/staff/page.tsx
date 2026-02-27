import type { Metadata } from "next";
import { DayNav } from "@/components/day-nav";
import { MarkForm } from "@/components/mark-form";
import { Empty, PageHeader } from "@/components/ui/page";
import type { Schemas } from "@/lib/api";
import { dateFrom, showDay, today } from "@/lib/format";
import { read } from "@/lib/server";

export const metadata: Metadata = { title: "Staff attendance" };

export default async function Page({ searchParams }: PageProps<"/attendance/staff">) {
  const date = dateFrom((await searchParams).date), path = `/staff-attendance?date=${date}`;
  const staff = await read<Schemas["StaffRow"][]>(path);
  const taken = staff.some((s) => s.status);
  return (
    <>
      <PageHeader title="Staff attendance">{`${showDay(date)}. ${taken ? "Already saved. You can correct it." : "Everyone starts present. Mark who isn't."}`}</PageHeader>
      <DayNav path="/attendance/staff" date={date} max={today()} />
      {date > today() || staff.length === 0 ? (
        <Empty title="Nobody to mark">Choose a date up to today on which people worked here.</Empty>
      ) : (
        <MarkForm key={date} path={path} taken={taken} halfDay people={staff.map((s) => ({ ...s, detail: `${s.employeeNo}${s.jobTitle && `, ${s.jobTitle}`}` }))} />
      )}
    </>
  );
}
