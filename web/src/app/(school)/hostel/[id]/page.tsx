import type { Metadata } from "next";
import { ActionButton } from "@/components/action-button";
import { BedForm, RoomsForm } from "@/components/facilities";
import { Places } from "@/components/places";
import { SendForm, TextField } from "@/components/send-form";
import { Empty, PageHeader, Panel } from "@/components/ui/page";
import type { Schemas } from "@/lib/api";
import { className, showDate, showPhone, today } from "@/lib/format";
import { getSchool, read } from "@/lib/server";
import { HostelFields } from "../fields";

export const metadata: Metadata = { title: "Hostel" };

export default async function Page({ params }: PageProps<"/hostel/[id]">) {
  const { id } = await params;
  const { can } = await getSchool();
  const manage = can("hostel:manage");
  const [h, stays, past] = await Promise.all([
    read<Schemas["Hostel"]>(`/hostels/${id}`), read<Schemas["Stay"][]>(`/stays?hostelId=${id}`), read<Schemas["Stay"][]>(`/stays?past=true&hostelId=${id}`),
  ]);
  const free = h.rooms.filter((r) => r.taken < r.beds);
  return (
    <>
      <PageHeader title={h.name} actions={<Places taken={stays.length} of={h.rooms.reduce((n, r) => n + r.beds, 0)} what="beds" />}>
        {h.kind === "mixed" ? "For girls and boys" : `For ${h.kind}`}{h.warden && `. Warden ${h.warden}`}{h.wardenPhone && <>, <a href={`tel:${h.wardenPhone}`} className="whitespace-nowrap text-ink underline">{showPhone(h.wardenPhone)}</a></>}
      </PageHeader>
      <div className="grid items-start gap-5 xl:grid-cols-[minmax(0,1fr)_24rem]">
        <div className="grid min-w-0 gap-5">
          {h.rooms.length === 0 ? <Empty title="No rooms yet">{manage ? "Add rooms and their beds, then move students in." : "Rooms appear here once the school adds them."}</Empty> : (
            <Panel title="Rooms" flush>
              <ul className="divide-y">
                {h.rooms.map((r) => (
                  <li key={r.id} className="grid gap-x-6 gap-y-3 px-5 py-4 sm:grid-cols-[9rem_minmax(0,1fr)]">
                    <div>
                      <h3 className="mb-1 text-base font-semibold">Room {r.name}</h3>
                      <Places taken={r.taken} of={r.beds} what={r.beds === 1 ? "bed" : "beds"} />
                      {manage && (
                        <details className="mt-2">
                          <summary className="disclose">Change<span className="sr-only"> room {r.name}</span></summary>
                          <SendForm key={r.name + r.beds} method="PUT" path={`/rooms/${r.id}`} submit="Save" numbers={["beds"]} className="mt-3 grid gap-3">
                            <TextField name="name" label="Name" required maxLength={20} defaultValue={r.name} />
                            <TextField name="beds" label="Beds" type="number" required min={1} max={100} defaultValue={r.beds} />
                          </SendForm>
                          {r.taken === 0 && <p className="mt-3"><ActionButton method="DELETE" path={`/rooms/${r.id}`} confirm="Remove it and its history?" danger>Remove room</ActionButton></p>}
                        </details>
                      )}
                    </div>
                    {r.taken === 0 ? <p className="text-ink-soft">Nobody lives here.</p> : (
                      <ul className="divide-y">
                        {stays.filter((s) => s.roomId === r.id).map((s) => (
                          <li key={s.id} className="flex flex-wrap items-start justify-between gap-x-4 gap-y-1 py-2 first:pt-0 last:pb-0">
                            <span><span className="font-medium">{s.student}</span><span className="block text-ink-soft">{className(s.section)}{s.section && ", "}since {showDate(s.startedOn)}</span></span>
                            {manage && (
                              <details>
                                <summary className="disclose">Move out<span className="sr-only"> {s.student}</span></summary>
                                <SendForm path={`/stays/${s.id}/end`} submit="Move out" className="mt-2 grid gap-3"><TextField name="endedOn" label="Last day" type="date" required min={s.startedOn} max={today()} defaultValue={today()} /></SendForm>
                              </details>
                            )}
                          </li>
                        ))}
                      </ul>
                    )}
                  </li>
                ))}
              </ul>
            </Panel>
          )}
          {past.length > 0 && (
            <details>
              <summary className="disclose">Students who moved out ({past.length})</summary>
              <ul className="mt-3 divide-y rounded-lg border bg-paper">
                {past.map((s) => <li key={s.id} className="flex flex-wrap justify-between gap-x-4 px-5 py-2.5"><span><span className="font-medium">{s.student}</span>, room {s.room}</span><span className="text-ink-soft">{showDate(s.startedOn)} to {showDate(s.endedOn)}</span></li>)}
              </ul>
            </details>
          )}
        </div>
        {manage && (
          <div className="grid gap-5">
            {h.rooms.length > 0 && (
              <Panel title="Move a student in" note={free.length ? "For a change of room, choose the student again." : undefined}>
                {free.length === 0 ? <p className="text-ink-soft">Every bed is taken.</p> : <BedForm rooms={free.map((r) => ({ value: r.id, label: `${r.name}, ${r.beds - r.taken} free` }))} />}
              </Panel>
            )}
            <Panel title="Add rooms"><RoomsForm hostel={id} /></Panel>
            <Panel title="Details">
              <SendForm method="PUT" path={`/hostels/${id}`} submit="Save details" done="Saved." className="grid gap-4"><HostelFields hostel={h} /></SendForm>
              {stays.length === 0 && <p className="mt-6 border-t pt-4"><ActionButton method="DELETE" path={`/hostels/${id}`} confirm="Remove this hostel, its rooms and history?" danger goTo="/hostel">Remove hostel</ActionButton></p>}
            </Panel>
          </div>
        )}
      </div>
    </>
  );
}
