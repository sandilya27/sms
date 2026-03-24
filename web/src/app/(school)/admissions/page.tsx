import type { Metadata } from "next";
import Link from "next/link";
import { ActionButton } from "@/components/action-button";
import { AdmissionState, steps } from "@/components/admissions";
import { Pager, toQuery } from "@/components/people-list";
import { Button, buttonVariants } from "@/components/ui/button";
import { Input, Select } from "@/components/ui/input";
import { Empty, PageHeader, Panel } from "@/components/ui/page";
import { Tag } from "@/components/ui/status";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { YearTabs } from "@/components/year-tabs";
import type { Schemas } from "@/lib/api";
import { className, currentYear, showDate, showPhone, showWhen, today } from "@/lib/format";
import { getSchool, read } from "@/lib/server";

export const metadata: Metadata = { title: "Admissions" };

export default async function Page({ searchParams }: PageProps<"/admissions">) {
  const { year: asked, classId, status = "open", search, page } = (await searchParams) as Record<string, string | undefined>;
  const { can } = await getSchool();
  const [years, opening, school] = await Promise.all([
    read<Schemas["AcademicYear"][]>("/academic-years"), read<Schemas["Opening"]>("/admissions/opening"), can("school:read") ? read<Schemas["Settings"]>("/school") : null,
  ]);
  const year = years.find((y) => y.id === asked) ?? years.find((y) => y.id === opening.yearId) ?? currentYear(years);
  if (!year) return <><PageHeader title="Admissions" /><Empty title="Add an academic year first">Applications are for a class in a year. <Link href="/academic-years" className="text-ink underline">Add the year</Link> you are admitting children for.</Empty></>;

  const [list, seats] = await Promise.all([
    read<Schemas["AdmissionPage"]>("/admissions" + toQuery({ yearId: year.id, classId, status: status === "all" ? "" : status, search, page })),
    read<Schemas["ClassSeats"][]>(`/academic-years/${year.id}/admission-seats`),
  ]);
  const isOpen = opening.yearId === year.id, filtered = Boolean(classId || search || status !== "open");
  return (
    <>
      <PageHeader title="Admissions" actions={can("admissions:manage") && <Link href={`/admissions/new?year=${year.id}`} className={buttonVariants()}>Add an application</Link>}>
        From the family&apos;s first form to the child&apos;s place in a class.
      </PageHeader>
      {years.length > 1 && <YearTabs years={years} current={year.id} path="/admissions" />}
      <div className="grid items-start gap-5 xl:grid-cols-[minmax(0,1fr)_22rem]">
        <div className="min-w-0">
          <form role="search" className="mb-4 flex flex-wrap gap-2">
            <input type="hidden" name="year" value={year.id} />
            <Input name="search" type="search" aria-label="Search" defaultValue={search} placeholder="Name, mobile or number" maxLength={100} className="max-w-64" />
            <Select name="status" aria-label="Step" defaultValue={status} className="w-auto">
              <option value="open">Not finished</option>
              {Object.entries(steps).map(([value, [, name]]) => <option key={value} value={value}>{name}</option>)}
              <option value="all">Every application</option>
            </Select>
            <Select name="classId" aria-label="Class" defaultValue={classId ?? ""} className="w-auto">
              <option value="">Every class</option>
              {seats.map((c) => <option key={c.id} value={c.id}>{className(c.name)}</option>)}
            </Select>
            <Button type="submit" variant="outline">Show</Button>
          </form>
          {list.total === 0 ? (
            <Empty title={filtered ? "No applications match" : `No applications for ${year.name} yet`}>{filtered ? "Try another name, step or class." : "Open admissions to take applications online, or add the ones made on paper."}</Empty>
          ) : (
            <Table label="Applications">
              <TableHeader><tr><TableHead>Child</TableHead><TableHead className="max-sm:hidden">Guardian</TableHead><TableHead className="max-md:hidden">Received</TableHead><TableHead>Step</TableHead></tr></TableHeader>
              <TableBody>
                {list.applications.map((a) => (
                  <TableRow key={a.id}>
                    <TableCell><Link href={`/admissions/${a.id}`} className="link">{a.name}</Link><span className="block text-xs text-ink-soft">{className(a.class)}, <span className="whitespace-nowrap">{a.number}</span></span></TableCell>
                    <TableCell className="max-sm:hidden">{a.guardian}<a href={`tel:${a.phone}`} className="block w-fit whitespace-nowrap underline">{showPhone(a.phone)}</a></TableCell>
                    <TableCell className="whitespace-nowrap max-md:hidden">{showDate(a.createdAt)}</TableCell>
                    <TableCell>
                      <AdmissionState status={a.status} />
                      {a.status === "interview" && a.interviewAt && <span className="mt-1 block text-xs text-ink-soft">{showWhen(a.interviewAt)}</span>}
                      {a.status === "offered" && <span className={a.offerUntil < today() ? "mt-1 block text-xs font-medium text-bad" : "mt-1 block text-xs text-ink-soft"}>{a.offerUntil < today() ? "Ended" : "Until"} {showDate(a.offerUntil)}</span>}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
          <Pager path="/admissions" query={{ year: year.id, classId, status, search, page }} total={list.total} />
        </div>

        <div className="grid gap-5 md:max-xl:grid-cols-2">
          <Panel title="Applying online" actions={<Tag tone={isOpen ? "good" : "note"}>{isOpen ? "Open" : "Closed"}</Tag>}>
            {isOpen ? (
              <><p>Families can apply for {year.name} on your school&apos;s own page{school ? ". Share this address:" : "."}</p>{school && <p className="mt-2"><a href={`/s/${school.code}/apply`} target="_blank" className="link break-all">{`/s/${school.code}/apply`}</a></p>}</>
            ) : <p className="text-ink-soft">{opening.yearId ? `The form is open for ${years.find((y) => y.id === opening.yearId)?.name}. Opening it for ${year.name} moves it to this year.` : `Open the form to let families apply for ${year.name} from your school's own page.`}</p>}
            {can("admissions:decide") && <p className="mt-4"><ActionButton key={String(isOpen)} method="PUT" path="/admissions/opening" body={{ yearId: isOpen ? null : year.id }} confirm={isOpen ? "Stop taking applications?" : undefined}>{isOpen ? "Close" : `Open for ${year.name}`}</ActionButton></p>}
          </Panel>
          <Panel title={`Seats in ${year.name}`} note="Free seats, after students and offers." flush>
            <ul className="divide-y">
              {seats.map((c) => {
                const free = c.seats - c.students - c.offered;
                return (
                  <li key={c.id} className="flex items-baseline justify-between gap-4 px-5 py-2.5">
                    <span><span className="font-medium">{className(c.name)}</span>{c.waiting > 0 && <span className="block text-xs text-ink-soft">{c.waiting} waiting for a decision</span>}</span>
                    <span className={free <= 0 ? "text-right font-semibold text-bad" : "text-right font-semibold"}>{c.seats === 0 ? "No sections" : free < 0 ? `${-free} too many` : free}<span className="font-normal text-ink-soft">{c.seats > 0 && free >= 0 && ` of ${c.seats}`}</span></span>
                  </li>
                );
              })}
            </ul>
          </Panel>
        </div>
      </div>
    </>
  );
}
