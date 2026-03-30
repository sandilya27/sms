import type { Metadata } from "next";
import Link from "next/link";
import { Details } from "@/components/people-list";
import { Places } from "@/components/places";
import { buttonVariants } from "@/components/ui/button";
import { Empty, PageHeader } from "@/components/ui/page";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { showPhone, showTime } from "@/lib/format";
import { getSchool, read } from "@/lib/server";

export const metadata: Metadata = { title: "Transport" };

export default async function Page() {
  const { can } = await getSchool();
  if (!can("transport:report")) return <Mine />;
  const routes = await read<Schemas["RouteRow"][]>("/routes"), manage = can("transport:manage");
  const riders = routes.reduce((n, r) => n + r.riders, 0);
  return (
    <>
      <PageHeader title="Transport" actions={manage && <Link href="/transport/new" className={buttonVariants()}>Add a route</Link>}>
        {routes.length > 0 && `${riders} ${riders === 1 ? "student travels" : "students travel"} on ${routes.length} ${routes.length === 1 ? "route" : "routes"}.`}
      </PageHeader>
      {routes.length === 0 ? <Empty title="No bus routes yet">{manage ? "Add a route with its stops, then give students a seat." : "Routes appear here once the school adds them."}</Empty> : (
        <Table label="Bus routes">
          <TableHeader><tr><TableHead>Route</TableHead><TableHead className="max-sm:hidden">Driver</TableHead><TableHead className="max-md:hidden">Stops</TableHead><TableHead>Seats</TableHead></tr></TableHeader>
          <TableBody>
            {routes.map((r) => (
              <TableRow key={r.id}>
                <TableCell><Link href={`/transport/${r.id}`} className="link">{r.name}</Link>{r.vehicle && <span className="block text-ink-soft">{r.vehicle}</span>}</TableCell>
                <TableCell className="max-sm:hidden">{r.driver}{r.driverPhone && <a href={`tel:${r.driverPhone}`} className="block w-fit whitespace-nowrap underline">{showPhone(r.driverPhone)}</a>}</TableCell>
                <TableCell className="max-md:hidden">{r.stops}</TableCell>
                <TableCell><Places taken={r.riders} of={r.seats} what="seats" /></TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </>
  );
}

/** What a family sees: where and when, and whom to call. */
async function Mine() {
  const rides = await read<Schemas["Ride"][]>("/rides");
  return (
    <>
      <PageHeader title="Transport" />
      {rides.length === 0 ? <Empty title="No school bus">When the school gives a seat on a bus, its stop, times and driver appear here.</Empty> : (
        <div className="grid gap-8">
          {rides.map((r) => (
            <section key={r.id}>
              <h2 className="mb-3 text-lg font-semibold">{r.student}</h2>
              <Details items={[
                ["Stop", r.stop], ["Morning", r.pickup && showTime(r.pickup)], ["Afternoon", r.dropoff && showTime(r.dropoff)], ["Route", r.route], ["Vehicle", r.vehicle],
                ["Driver", r.driver && <>{r.driver}{r.driverPhone && <a href={`tel:${r.driverPhone}`} className="block w-fit underline">{showPhone(r.driverPhone)}</a>}</>],
              ]} />
            </section>
          ))}
        </div>
      )}
    </>
  );
}
