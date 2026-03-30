import { SelectField, TextField } from "@/components/send-form";
import type { Schemas } from "@/lib/api";
import { showPhone } from "@/lib/format";

export const kinds = [{ value: "girls", label: "Girls" }, { value: "boys", label: "Boys" }, { value: "mixed", label: "Girls and boys" }];

export function HostelFields({ hostel }: { hostel?: Schemas["Hostel"] }) {
  return (
    <>
      <TextField name="name" label="Name" required maxLength={60} defaultValue={hostel?.name} />
      <SelectField name="kind" label="For" options={kinds} defaultValue={hostel?.kind} />
      <TextField name="warden" label="Warden" maxLength={120} defaultValue={hostel?.warden} />
      <TextField name="wardenPhone" label="Warden's mobile number" type="tel" hint="Families of students here can see it" maxLength={20} defaultValue={hostel && showPhone(hostel.wardenPhone)} />
    </>
  );
}
