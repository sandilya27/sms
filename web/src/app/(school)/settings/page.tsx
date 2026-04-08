import type { Metadata } from "next";
import Link from "next/link";
import { Details } from "@/components/people-list";
import { SelectField, SendForm, TextField } from "@/components/send-form";
import { buttonVariants } from "@/components/ui/button";
import { PageHeader, Panel } from "@/components/ui/page";
import type { Schemas } from "@/lib/api";
import { states } from "@/lib/format";
import { getSchool, read } from "@/lib/server";
import { OnlinePayments } from "./payments";

export const metadata: Metadata = { title: "School settings" };

export default async function Page() {
  const { can } = await getSchool();
  const s = await read<Schemas["Settings"]>("/school");
  return (
    <>
      <PageHeader title="School settings" actions={can("school:manage") && <Link href="/branding" className={buttonVariants({ variant: "outline" })}>Logo and colours</Link>}>{`School code: ${s.code}`}</PageHeader>
      {!can("school:manage") ? (
        <Details items={[["Name", s.name], ["Phone", s.phone], ["Email", s.email], ["Address", [s.address, s.city, s.state, s.pin].filter(Boolean).join(", ")]]} />
      ) : (
        <Panel className="max-w-4xl"><SendForm method="PUT" path="/school" submit="Save settings" done="Saved." className="grid gap-x-6 gap-y-5 sm:grid-cols-2">
          <TextField name="name" label="School name" required maxLength={120} defaultValue={s.name} />
          <TextField name="phone" label="Phone" type="tel" maxLength={30} defaultValue={s.phone} />
          <TextField name="email" label="Email" type="email" maxLength={254} defaultValue={s.email} />
          <TextField name="address" label="Address" maxLength={300} defaultValue={s.address} />
          <TextField name="city" label="City" maxLength={80} defaultValue={s.city} />
          <SelectField name="state" label="State" empty="Choose" defaultValue={s.state} options={states} />
          <TextField name="pin" label="PIN code" inputMode="numeric" maxLength={6} pattern="[1-9][0-9]{5}" title="6 digits" defaultValue={s.pin} />
          <SelectField name="attendanceMode" label="Student attendance" hint="Every period follows the timetable. Attendance already taken is kept if you change this." defaultValue={s.attendanceMode} options={[{ value: "day", label: "Once a day" }, { value: "period", label: "Every period" }]} />
        </SendForm></Panel>
      )}
      {can("school:manage") && <OnlinePayments />}
    </>
  );
}
