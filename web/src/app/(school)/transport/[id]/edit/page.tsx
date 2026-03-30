import type { Metadata } from "next";
import Link from "next/link";
import { RouteForm } from "@/components/facilities";
import { PageHeader, Panel } from "@/components/ui/page";
import type { Schemas } from "@/lib/api";
import { read } from "@/lib/server";

export const metadata: Metadata = { title: "Change route" };

export default async function Page({ params }: PageProps<"/transport/[id]/edit">) {
  const route = await read<Schemas["BusRoute"]>(`/routes/${(await params).id}`);
  return (
    <div className="max-w-3xl">
      <PageHeader title={`Change ${route.name}`}>A stop that students use can&apos;t be removed until they move. <Link href={`/transport/${route.id}`} className="text-ink underline">Back to the route</Link></PageHeader>
      {/* New stops get their ids on saving, so the form starts again from the saved route. */}
      <Panel><RouteForm key={route.stops.map((s) => s.id).join()} route={route} /></Panel>
    </div>
  );
}
