import type { Metadata } from "next";
import Link from "next/link";
import { Details } from "@/components/people-list";
import { Places } from "@/components/places";
import { buttonVariants } from "@/components/ui/button";
import { Empty, PageHeader } from "@/components/ui/page";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { showDate, showPhone } from "@/lib/format";
import { getSchool, read } from "@/lib/server";
import { kinds } from "./fields";

export const metadata: Metadata = { title: "Hostel" };

export default async function Page() {
  const { can } = await getSchool();
  if (!can("hostel:report")) return <Mine />;
  const hostels = await read<Schemas["HostelRow"][]>("/hostels"), manage = can("hostel:manage");
  const living = hostels.reduce((n, h) => n + h.taken, 0);
  return (
    <>
      <PageHeader title="Hostel" actions={manage && <Link href="/hostel/new" className={buttonVariants()}>Add a hostel</Link>}>
        {hostels.length > 0 && `${living} ${living === 1 ? "student lives" : "students live"} at the school.`}
      </PageHeader>
      {hostels.length === 0 ? <Empty title="No hostels yet">{manage ? "Add a hostel and its rooms, then move students in." : "Hostels appear here once the school adds them."}</Empty> : (
        <Table label="Hostels">
          <TableHeader><tr><TableHead>Hostel</TableHead><TableHead className="max-sm:hidden">Warden</TableHead><TableHead className="max-md:hidden">Rooms</TableHead><TableHead>Beds</TableHead></tr></TableHeader>
          <TableBody>
            {hostels.map((h) => (
              <TableRow key={h.id}>
                <TableCell><Link href={`/hostel/${h.id}`} className="link">{h.name}</Link><span className="block text-ink-soft">{kinds.find((k) => k.value === h.kind)?.label}</span></TableCell>
                <TableCell className="max-sm:hidden">{h.warden}{h.wardenPhone && <a href={`tel:${h.wardenPhone}`} className="block w-fit whitespace-nowrap underline">{showPhone(h.wardenPhone)}</a>}</TableCell>
                <TableCell className="max-md:hidden">{h.rooms}</TableCell>
                <TableCell><Places taken={h.taken} of={h.beds} what="beds" /></TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </>
  );
}

async function Mine() {
  const stays = await read<Schemas["Stay"][]>("/stays");
  return (
    <>
      <PageHeader title="Hostel" />
      {stays.length === 0 ? <Empty title="Not in a hostel">When the school gives a bed in a hostel, the room and the warden&apos;s number appear here.</Empty> : (
        <div className="grid gap-8">
          {stays.map((s) => (
            <section key={s.id}>
              <h2 className="mb-3 text-lg font-semibold">{s.student}</h2>
              <Details items={[
                ["Hostel", s.hostel], ["Room", s.room], ["Since", showDate(s.startedOn)],
                ["Warden", s.warden && <>{s.warden}{s.wardenPhone && <a href={`tel:${s.wardenPhone}`} className="block w-fit underline">{showPhone(s.wardenPhone)}</a>}</>],
              ]} />
            </section>
          ))}
        </div>
      )}
    </>
  );
}
