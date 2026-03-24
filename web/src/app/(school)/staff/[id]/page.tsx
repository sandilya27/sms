import type { Metadata } from "next";
import Link from "next/link";
import { Details } from "@/components/people-list";
import { SelectField, SendForm, TextField } from "@/components/send-form";
import { buttonVariants } from "@/components/ui/button";
import { PageHeader, Panel } from "@/components/ui/page";
import { Tag } from "@/components/ui/status";
import type { Schemas } from "@/lib/api";
import { showDate, showPhone, today } from "@/lib/format";
import { staffRoles } from "@/lib/roles";
import { getSchool, read } from "@/lib/server";
import { StaffFields } from "../fields";

export const metadata: Metadata = { title: "Staff member" };

export default async function Page({ params }: PageProps<"/staff/[id]">) {
  const { id } = await params;
  const { can } = await getSchool();
  const e = await read<Schemas["Employee"]>(`/employees/${id}`);
  return (
    <>
      <PageHeader title={e.name} actions={
        <div className="flex flex-wrap items-center gap-2">
          {e.leftOn && <Tag tone="warn">{`Left on ${showDate(e.leftOn)}`}</Tag>}
          {can("staff_attendance:read") && <Link href={`/staff/${id}/attendance`} className={buttonVariants({ variant: "outline" })}>Attendance</Link>}
          {can("payroll:report") && <Link href={`/staff/${id}/salary`} className={buttonVariants({ variant: "outline" })}>Salary</Link>}
          {can("leave:decide") && can("roles:read") && !e.leftOn && <Link href={`/leave/new?employee=${id}`} className={buttonVariants({ variant: "outline" })}>Record leave</Link>}
        </div>
      }>
        {`Employee no ${e.employeeNo}. ${e.jobTitle || (e.kind === "teacher" ? "Teacher" : "Staff")}.`}
      </PageHeader>
      <div className="grid items-start gap-5 xl:grid-cols-[minmax(0,1fr)_20rem]">
        {can("employees:manage") ? (
          <Panel title="Details">
            <SendForm method="PUT" path={`/employees/${id}`} submit="Save details" done="Saved." className="grid gap-x-6 gap-y-5 sm:grid-cols-2">
              <StaffFields person={e} />
              <TextField name="leftOn" label="Left on" type="date" hint="Leave empty while they work here. Saving a date ends their access at once." max={today()} defaultValue={e.leftOn} />
            </SendForm>
          </Panel>
        ) : (
          <Details items={[["Kind", e.kind === "teacher" ? "Teacher" : "Staff"], ["Mobile number", showPhone(e.phone)], ["Email", e.email], ["Joined on", showDate(e.joinedOn)]]} />
        )}
        {can("roles:manage") && !e.leftOn && (
          <Panel title="Signing in">
            <p className="mb-4">{e.canSignIn ? <Tag tone="good">Can sign in</Tag> : e.invited ? <Tag tone="note">Invitation sent</Tag> : <span className="text-ink-soft">No account yet.</span>}</p>
            {e.email ? (
              <SendForm path={`/employees/${id}/invitation`} submit={e.canSignIn ? "Send role invitation" : e.invited ? "Send invitation again" : "Send invitation"} done={`Sent to ${e.email}. The link works for 7 days.`} keep>
                <SelectField name="role" label={e.canSignIn ? "Give another role" : "Role"} hint="What they will be able to see and do" defaultValue={e.kind} options={staffRoles} />
              </SendForm>
            ) : <p className="text-ink-soft">Add an email address to invite them.</p>}
          </Panel>
        )}
      </div>
    </>
  );
}
