import { SelectField, TextField } from "@/components/send-form";
import type { Schemas } from "@/lib/api";
import { className, today } from "@/lib/format";
import { read } from "@/lib/server";

export function StudentFields({ student }: { student?: Schemas["Student"] }) {
  return (
    <>
      <TextField name="name" label="Full name" required maxLength={120} defaultValue={student?.name} />
      <TextField name="admissionNo" label="Admission number" required maxLength={40} defaultValue={student?.admissionNo} />
      <TextField name="dateOfBirth" label="Date of birth" type="date" required max={today()} defaultValue={student?.dateOfBirth} />
      <SelectField name="gender" label="Gender" required empty="Choose" defaultValue={student?.gender ?? ""} options={["Female", "Male", "Other"].map((g) => ({ value: g.toLowerCase(), label: g }))} />
      <TextField name="admittedOn" label="Admitted on" type="date" required max={today()} defaultValue={student?.admittedOn ?? today()} />
      <TextField name="address" label="Address" maxLength={300} defaultValue={student?.address} />
    </>
  );
}

/** Sections of every unfinished year, for a select. */
export async function openSections() {
  const years = (await read<Schemas["AcademicYear"][]>("/academic-years")).filter((y) => y.endsOn >= today());
  const lists = await Promise.all(years.map((y) => read<Schemas["Section"][]>(`/academic-years/${y.id}/sections`)));
  return lists.flat().map((s) => ({
    value: s.id,
    label: `${className(`${s.className} ${s.name}`)}, ${s.yearName} (${Math.max(s.capacity - s.students, 0)} seats left)`,
  }));
}
