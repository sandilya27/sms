import { SelectField, TextField } from "@/components/send-form";
import type { Schemas } from "@/lib/api";
import { showPhone, today } from "@/lib/format";

export function StaffFields({ person }: { person?: Schemas["Employee"] }) {
  return (
    <>
      <TextField name="name" label="Full name" required maxLength={120} defaultValue={person?.name} />
      <TextField name="employeeNo" label="Employee number" required maxLength={40} defaultValue={person?.employeeNo} />
      <SelectField name="kind" label="Kind" defaultValue={person?.kind} options={[{ value: "teacher", label: "Teacher" }, { value: "staff", label: "Other staff" }]} />
      <TextField name="jobTitle" label="Job title" maxLength={80} defaultValue={person?.jobTitle} />
      <TextField name="phone" label="Mobile number" type="tel" maxLength={20} defaultValue={person && showPhone(person.phone)} />
      <TextField name="email" label="Email" type="email" hint="Needed to invite them" maxLength={254} defaultValue={person?.email} />
      <TextField name="joinedOn" label="Joined on" type="date" required max={today()} defaultValue={person?.joinedOn ?? today()} />
    </>
  );
}
