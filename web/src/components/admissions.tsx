import { SelectField, TextArea, TextField } from "@/components/send-form";
import { Tag, type Tone } from "@/components/ui/status";
import type { Schemas } from "@/lib/api";
import { today } from "@/lib/format";

export type Step = Schemas["Admission"]["status"];
export const steps: Record<Step, [Tone, string]> = {
  new: ["warn", "New"], review: ["note", "In review"], interview: ["note", "Interview"], waitlist: ["note", "Waiting list"],
  offered: ["good", "Offered"], enrolled: ["good", "Enrolled"], rejected: ["bad", "Turned down"], withdrawn: ["note", "Withdrawn"],
};

export const AdmissionState = ({ status }: { status: Step }) => <Tag tone={steps[status][0]}>{steps[status][1]}</Tag>;

const choices = (names: string[]) => names.map((n) => ({ value: n.toLowerCase(), label: n }));

/** The child's and the guardian's details, for the family's form and the office's. */
export function ApplicantFields({ of: a, classes, classId }: { of?: Schemas["Admission"]; classes: { value: string; label: string }[]; classId?: string }) {
  return (
    <>
      <h2 className="col-span-full text-lg font-semibold">The child</h2>
      <TextField name="name" label="Child's full name" required maxLength={120} defaultValue={a?.name} />
      <SelectField name="classId" label="Class wanted" required empty="Choose" defaultValue={classId ?? ""} options={classes} />
      <TextField name="dateOfBirth" label="Date of birth" type="date" required max={today()} defaultValue={a?.dateOfBirth} />
      <SelectField name="gender" label="Gender" required empty="Choose" defaultValue={a?.gender ?? ""} options={choices(["Female", "Male", "Other"])} />
      <TextField name="previousSchool" label="Present school" hint="Leave empty if this is the first" maxLength={120} defaultValue={a?.previousSchool} />
      <h2 className="col-span-full mt-3 text-lg font-semibold">The parent or guardian</h2>
      <TextField name="guardian" label="Parent's or guardian's name" required maxLength={120} defaultValue={a?.guardian} />
      <SelectField name="relation" label="Relation to the child" required empty="Choose" defaultValue={a?.relation ?? ""} options={choices(["Mother", "Father", "Guardian"])} />
      <TextField name="phone" label="Mobile number" type="tel" required maxLength={20} defaultValue={a?.phone} />
      <TextField name="email" label="Email" type="email" hint="News about the application goes here" maxLength={254} defaultValue={a?.email} />
      <div className="col-span-full"><TextArea name="address" label="Home address" rows={3} maxLength={300} className="min-h-20" defaultValue={a?.address} /></div>
    </>
  );
}
