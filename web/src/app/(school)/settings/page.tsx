import type { Metadata } from "next";
import { Details } from "@/components/people-list";
import { SelectField, SendForm, TextField } from "@/components/send-form";
import { schoolColours, Tie } from "@/components/ui/colours";
import { PageHeader } from "@/components/ui/page";
import type { Schemas } from "@/lib/api";
import { states } from "@/lib/format";
import { getSchool, read } from "@/lib/server";

export const metadata: Metadata = { title: "School settings" };

export default async function Page() {
  const { can } = await getSchool();
  const s = await read<Schemas["Settings"]>("/school");
  return (
    <>
      <PageHeader title="School settings">{`School code: ${s.code}`}</PageHeader>
      {!can("school:manage") ? (
        <Details items={[["Name", s.name], ["Phone", s.phone], ["Email", s.email], ["Address", [s.address, s.city, s.state, s.pin].filter(Boolean).join(", ")]]} />
      ) : (
        <SendForm method="PUT" path="/school" submit="Save settings" done="Saved." className="grid max-w-2xl gap-x-6 gap-y-5 sm:grid-cols-2">
          <TextField name="name" label="School name" required maxLength={120} defaultValue={s.name} />
          <TextField name="phone" label="Phone" type="tel" maxLength={30} defaultValue={s.phone} />
          <TextField name="email" label="Email" type="email" maxLength={254} defaultValue={s.email} />
          <TextField name="address" label="Address" maxLength={300} defaultValue={s.address} />
          <TextField name="city" label="City" maxLength={80} defaultValue={s.city} />
          <SelectField name="state" label="State" empty="Choose" defaultValue={s.state} options={states} />
          <TextField name="pin" label="PIN code" inputMode="numeric" maxLength={6} pattern="[1-9][0-9]{5}" title="6 digits" defaultValue={s.pin} />
          <SelectField name="attendanceMode" label="Student attendance" hint="Every period follows the timetable. Attendance already taken is kept if you change this." defaultValue={s.attendanceMode} options={[{ value: "day", label: "Once a day" }, { value: "period", label: "Every period" }]} />
          <fieldset className="col-span-full">
            <legend className="mb-2 text-sm font-semibold">School colours</legend>
            <div className="grid grid-cols-2 gap-2 sm:grid-cols-4">
              {schoolColours.map((c) => (
                <label key={c} className="flex h-12 cursor-pointer items-center gap-3 rounded-md border border-rule-strong pr-3 hover:bg-wash has-checked:border-ink has-checked:font-bold has-checked:inset-ring has-checked:inset-ring-ink has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-focus">
                  <Tie colours={c} className="w-8" />
                  <input type="radio" name="colours" value={c} defaultChecked={c === s.colours} className="sr-only" />
                  {c[0].toUpperCase() + c.slice(1)}
                </label>
              ))}
            </div>
          </fieldset>
        </SendForm>
      )}
    </>
  );
}
