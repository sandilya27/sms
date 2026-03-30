"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { PersonPicker } from "@/components/person-picker";
import { SelectField, SendForm, TextArea, TextField } from "@/components/send-form";
import { Button } from "@/components/ui/button";
import { Field } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Notice } from "@/components/ui/status";
import { type Schemas, send } from "@/lib/api";
import { className, showPhone, today } from "@/lib/format";
import { useSubmit } from "@/lib/use-submit";
import { splitList } from "@/lib/utils";

type Student = Schemas["Placeable"];
type Option = { value: string; label: string };
type Stop = { key: number; id?: string; name: string; pickup: string; dropoff: string };

/** Adds a route, or changes one, with its stops in the order the bus reaches them. */
export function RouteForm({ route }: { route?: Schemas["BusRoute"] }) {
  const router = useRouter();
  const [stops, setStops] = useState<Stop[]>(() => route?.stops.map((s, key) => ({ key, id: s.id, name: s.name, pickup: s.pickup, dropoff: s.dropoff })) ?? [{ key: 0, name: "", pickup: "", dropoff: "" }]);
  const [saved, setSaved] = useState(false);
  const set = (at: number, change: Partial<Stop>) => setStops(stops.map((s, i) => (i === at ? { ...s, ...change } : s)));
  const up = (at: number) => setStops(stops.map((s, i) => (i === at - 1 ? stops[at] : i === at ? stops[at - 1] : s)));

  const { onSubmit, pending, message, fields } = useSubmit(async (v) => {
    setSaved(false);
    const body = { name: v.name, vehicle: v.vehicle, seats: Number(v.seats), driver: v.driver, driverPhone: v.driverPhone, stops: stops.map(({ id, name, pickup, dropoff }) => ({ id, name, pickup, dropoff })) };
    const made = await send<{ id: string } | undefined>(route ? "PUT" : "POST", route ? `/routes/${route.id}` : "/routes", body);
    if (made) return router.push(`/transport/${made.id}`);
    setSaved(true);
    router.refresh();
  });
  return (
    <form method="post" onSubmit={onSubmit} className="grid gap-6">
      {message && <Notice tone="bad">{message}</Notice>}
      <div className="grid gap-x-6 gap-y-5 sm:grid-cols-2">
        <Field label="Route name" error={fields.name}><Input name="name" required maxLength={60} placeholder="Route 4, Indiranagar" defaultValue={route?.name} /></Field>
        <Field label="Seats for students" error={fields.seats}><Input name="seats" type="number" required min={1} max={200} defaultValue={route?.seats} /></Field>
        <Field label="Vehicle number" error={fields.vehicle}><Input name="vehicle" maxLength={30} defaultValue={route?.vehicle} /></Field>
        <span className="hidden sm:block" />
        <Field label="Driver" error={fields.driver}><Input name="driver" maxLength={120} defaultValue={route?.driver} /></Field>
        <Field label="Driver's mobile number" hint="Families on this route can see it" error={fields.driverPhone}><Input name="driverPhone" type="tel" maxLength={20} defaultValue={route && showPhone(route.driverPhone)} /></Field>
      </div>
      <fieldset>
        <legend className="font-semibold">Stops</legend>
        <p className="mb-3 text-ink-soft">In the order the bus reaches them in the morning.</p>
        <ol className="grid gap-3 max-sm:gap-5">
          {stops.map((s, i) => (
            <li key={s.key} className="grid grid-cols-2 items-end gap-2 sm:grid-cols-[minmax(0,1fr)_7.5rem_7.5rem_auto]">
              <div className="max-sm:col-span-full"><Field label={`Stop ${i + 1}`}><Input value={s.name} onChange={(e) => set(i, { name: e.target.value })} required maxLength={80} /></Field></div>
              <Field label="Morning"><Input type="time" value={s.pickup} onChange={(e) => set(i, { pickup: e.target.value })} /></Field>
              <Field label="Afternoon"><Input type="time" value={s.dropoff} onChange={(e) => set(i, { dropoff: e.target.value })} /></Field>
              <span className="flex gap-1 max-sm:col-span-full">
                <Button type="button" variant="ghost" size="sm" disabled={i === 0} aria-label={`Move stop ${i + 1} up`} onClick={() => up(i)}>Up</Button>
                <Button type="button" variant="ghost" size="sm" disabled={stops.length === 1} aria-label={`Remove stop ${i + 1}`} onClick={() => setStops(stops.filter((_, x) => x !== i))}>Remove</Button>
              </span>
            </li>
          ))}
        </ol>
        <Button type="button" variant="outline" size="sm" className="mt-3" disabled={stops.length >= 60} onClick={() => setStops([...stops, { key: Math.max(...stops.map((s) => s.key)) + 1, name: "", pickup: "", dropoff: "" }])}>Add a stop</Button>
      </fieldset>
      {saved && !message && !pending && <Notice tone="good">Saved.</Notice>}
      <Button type="submit" pending={pending} className="justify-self-start">{route ? "Save route" : "Add route"}</Button>
    </form>
  );
}

const studentDetail = (s: Student) => [className(s.section), s.admissionNo, s.nowIn && `now in ${s.nowIn}`].filter(Boolean).join(", ");

/** Finds a student, then shows the rest of the form for them. */
function ForStudent({ path, children }: { path: string; children: (student: Student, saved: () => void) => React.ReactNode }) {
  const [student, setStudent] = useState<Student | null>(null);
  const [last, setLast] = useState("");
  return (
    <div className="grid gap-4">
      {last && !student && <Notice tone="good">Saved for {last}.</Notice>}
      <PersonPicker<Student> label="Student" path={path} detail={studentDetail} picked={student} onPick={setStudent} />
      {student && children(student, () => { setLast(student.name); setStudent(null); })}
    </div>
  );
}

export function SeatForm({ stops }: { stops: Option[] }) {
  return (
    <ForStudent path="/transport/students">
      {(s, saved) => (
        <SendForm path="/rides" extra={{ studentId: s.id }} submit={s.nowIn ? "Move here" : "Give a seat"} onSaved={saved} className="grid gap-4">
          <SelectField name="stopId" label="Stop" required options={stops} />
        </SendForm>
      )}
    </ForStudent>
  );
}

export function BedForm({ rooms }: { rooms: Option[] }) {
  return (
    <ForStudent path="/hostel/students">
      {(s, saved) => (
        <SendForm path="/stays" extra={{ studentId: s.id }} submit={s.nowIn ? "Move here" : "Move in"} onSaved={saved} className="grid gap-4">
          <SelectField name="roomId" label="Room" required options={rooms} />
          <TextField name="startedOn" label="From" type="date" required max={today()} defaultValue={today()} />
        </SendForm>
      )}
    </ForStudent>
  );
}

export function RoomsForm({ hostel }: { hostel: string }) {
  return (
    <SendForm path={`/hostels/${hostel}/rooms`} submit="Add rooms" done="Added." numbers={["beds"]} toBody={(v) => ({ ...v, names: splitList(v.names) })} className="grid gap-4">
      <TextArea name="names" label="Room names or numbers" hint="One on each line, or with commas between them" required className="min-h-20" />
      <TextField name="beds" label="Beds in each" type="number" required min={1} max={100} defaultValue={3} />
    </SendForm>
  );
}
