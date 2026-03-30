import type { Metadata } from "next";
import Link from "next/link";
import { ActionButton } from "@/components/action-button";
import { SeatForm } from "@/components/facilities";
import { Places } from "@/components/places";
import { PageHeader, Panel } from "@/components/ui/page";
import type { Schemas } from "@/lib/api";
import { className, showPhone, showTime } from "@/lib/format";
import { getSchool, read } from "@/lib/server";

export const metadata: Metadata = { title: "Bus route" };

export default async function Page({ params }: PageProps<"/transport/[id]">) {
  const { id } = await params;
  const { can } = await getSchool();
  const manage = can("transport:manage");
  const [route, rides] = await Promise.all([read<Schemas["BusRoute"]>(`/routes/${id}`), read<Schemas["Ride"][]>(`/rides?routeId=${id}`)]);
  const stops = route.stops.map((s) => ({ ...s, on: rides.filter((r) => r.stopId === s.id) }));
  return (
    <>
      <PageHeader title={route.name} actions={<Places taken={rides.length} of={route.seats} what="seats" />}>
        {route.vehicle}{route.vehicle && route.driver && ", "}{route.driver}{route.driverPhone && <>{(route.vehicle || route.driver) && ", "}<a href={`tel:${route.driverPhone}`} className="whitespace-nowrap text-ink underline">{showPhone(route.driverPhone)}</a></>}
      </PageHeader>
      <div className="grid items-start gap-5 xl:grid-cols-[minmax(0,1fr)_24rem]">
        <Panel title="Stops">
          <ol>
            {stops.map((s, i) => (
              <li key={s.id} className="relative pb-7 pl-8 last:pb-0">
                {i < stops.length - 1 && <span aria-hidden className="absolute top-3 bottom-[-0.75rem] left-[0.4375rem] w-0.5 bg-school-light" />}
                <span aria-hidden className="absolute top-1 left-0 size-4 rounded-full border-[3px] border-school bg-paper" />
                <div className="flex flex-wrap items-baseline justify-between gap-x-4">
                  <h3 className="font-semibold">{s.name}</h3>
                  <p className="text-ink-soft">{[s.pickup && `Morning ${showTime(s.pickup)}`, s.dropoff && `Afternoon ${showTime(s.dropoff)}`].filter(Boolean).join(", ")}</p>
                </div>
                {s.on.length === 0 ? <p className="mt-1 text-ink-soft">Nobody gets on here.</p> : (
                  <ul className="mt-2 divide-y border-y">
                    {s.on.map((r) => (
                      <li key={r.id} className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 py-2.5">
                        <span><span className="font-medium">{r.student}</span><span className="block text-ink-soft">{className(r.section)}</span></span>
                        <span className="flex flex-wrap items-center gap-x-4 gap-y-2">
                          {r.guardianPhone && <span className="sm:text-right">{r.guardian}<a href={`tel:${r.guardianPhone}`} className="block w-fit whitespace-nowrap underline sm:ml-auto">{showPhone(r.guardianPhone)}</a></span>}
                          {manage && <ActionButton method="DELETE" path={`/rides/${r.id}`} confirm={`Free ${r.student}'s seat?`} danger>Remove</ActionButton>}
                        </span>
                      </li>
                    ))}
                  </ul>
                )}
              </li>
            ))}
          </ol>
        </Panel>
        {manage && (
          <div className="grid gap-5">
            <Panel title="Give a student a seat" note="Moving a student here frees the seat they had."><SeatForm stops={route.stops.map((s) => ({ value: s.id, label: s.name }))} /></Panel>
            <Panel title="Route">
              <p><Link href={`/transport/${id}/edit`} className="link">Change the bus, driver or stops</Link></p>
              <p className="mt-4"><ActionButton method="DELETE" path={`/routes/${id}`} confirm="Remove this route and its history?" danger goTo="/transport">Remove route</ActionButton></p>
            </Panel>
          </div>
        )}
      </div>
    </>
  );
}
