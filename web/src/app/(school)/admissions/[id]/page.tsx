import type { Metadata } from "next";
import Link from "next/link";
import { ActionButton } from "@/components/action-button";
import { AdmissionState, ApplicantFields, steps } from "@/components/admissions";
import { LocalTime } from "@/components/local-time";
import { Details } from "@/components/people-list";
import { SelectField, SendForm, TextArea, TextField } from "@/components/send-form";
import { buttonVariants } from "@/components/ui/button";
import { PageHeader, Panel } from "@/components/ui/page";
import { Notice } from "@/components/ui/status";
import type { Schemas } from "@/lib/api";
import { className, showDate, showPhone, showWhen, today } from "@/lib/format";
import { getSchool, read } from "@/lib/server";
import { Move } from "./move";

export const metadata: Metadata = { title: "Application" };

const title = (s: string) => s[0].toUpperCase() + s.slice(1);

export default async function Page({ params }: PageProps<"/admissions/[id]">) {
  const { id } = await params;
  const { can } = await getSchool();
  const a = await read<Schemas["Admission"]>(`/admissions/${id}`);
  const manage = can("admissions:manage"), decide = can("admissions:decide");
  const closed = a.status === "rejected" || a.status === "withdrawn", open = !closed && a.status !== "enrolled";
  const [classes, sections] = await Promise.all([
    manage && a.status !== "enrolled" ? read<Schemas["Named"][]>("/classes") : [],
    manage && a.status === "offered" ? read<Schemas["Section"][]>(`/academic-years/${a.yearId}/sections`) : [],
  ]);
  const move = { id, emails: Boolean(a.email), today: today() };
  const choices = [
    { status: "interview", name: a.status === "interview" ? "Change the interview" : "Invite to an interview", submit: "Send invitation", show: true },
    { status: "offered", name: a.status === "offered" ? "Change the offer" : "Offer a place", submit: "Offer a place", show: decide },
    { status: "waitlist", name: "Put on the waiting list", submit: "Put on the waiting list", show: a.status !== "waitlist" },
    { status: "rejected", name: "Turn down", submit: "Turn down", show: decide },
    { status: "withdrawn", name: "The family no longer wants it", submit: "Close application", show: true },
  ] as const;
  return (
    <>
      <PageHeader title={a.name} actions={
        <div className="flex flex-wrap items-center gap-3">
          <AdmissionState status={a.status} />
          {a.studentId && <Link href={`/students/${a.studentId}`} className={buttonVariants()}>Open student record</Link>}
        </div>
      }>
        {`${className(a.class)} in ${a.year}. Application ${a.number}, ${a.online ? "sent online" : "added by the office"} on ${showDate(a.createdAt)}.`}
      </PageHeader>
      {a.status === "interview" && a.interviewAt && <Notice tone="note" className="mb-5">Interview on {showWhen(a.interviewAt)}</Notice>}
      {a.status === "offered" && <Notice tone={a.offerUntil < today() ? "warn" : "good"} className="mb-5">{a.offerUntil < today() ? `The offer ended on ${showDate(a.offerUntil)}. You can still enrol the child, change the offer or close the application.` : `A place is offered until ${showDate(a.offerUntil)}.`}</Notice>}
      <div className="grid items-start gap-5 xl:grid-cols-[minmax(0,1fr)_23rem]">
        <div className="grid min-w-0 gap-5">
          <Details items={[
            ["Born on", showDate(a.dateOfBirth)], ["Gender", title(a.gender)], ["Present school", a.previousSchool],
            [title(a.relation), a.guardian], ["Mobile number", <a key="p" href={`tel:${a.phone}`} className="underline">{showPhone(a.phone)}</a>], ["Email", a.email], ["Address", a.address],
          ]} />
          {manage && a.status !== "enrolled" && (
            <Panel>
              <details>
                <summary className="disclose">Correct these details</summary>
                <SendForm method="PUT" path={`/admissions/${id}`} submit="Save details" done="Saved." className="mt-4 grid gap-x-6 gap-y-5 sm:grid-cols-2">
                  <ApplicantFields of={a} classId={a.classId} classes={classes.map((c) => ({ value: c.id, label: className(c.name) }))} />
                </SendForm>
              </details>
            </Panel>
          )}
          <Panel title="What has happened" flush>
            <ol className="divide-y">
              {a.events.map((e, i) => (
                <li key={e.id} className="px-5 py-4">
                  <div className="flex flex-wrap items-baseline justify-between gap-x-4">
                    <p className="font-semibold">{e.status === "note" ? "Note" : e.status === "new" ? "Application received" : e.status === "review" && i < a.events.length - 2 ? "Back in review" : steps[e.status][1]}</p>
                    <p className="text-xs text-ink-soft">{e.by || (a.online ? "The family" : "The office")}, <LocalTime value={e.createdAt} /></p>
                  </div>
                  {e.message && <p className="mt-1 max-w-[65ch] break-words"><span className="text-ink-soft">To the family: </span>{e.message}</p>}
                  {e.note && <p className="mt-1 max-w-[65ch] break-words"><span className="text-ink-soft">School only: </span>{e.note}</p>}
                </li>
              ))}
            </ol>
          </Panel>
        </div>

        {manage && (
          <div className="grid gap-5 max-xl:row-start-1">
            {a.status === "offered" && (
              <Panel title="Enrol this child" note="Makes the student record with this guardian. Do it once the family accepts.">
                <SendForm path={`/admissions/${id}/enrol`} submit="Enrol" goTo="/students/:id" className="grid gap-4">
                  <SelectField name="sectionId" label="Section" required empty="Choose" options={sections.filter((s) => s.classId === a.classId).map((s) => ({ value: s.id, label: `${className(`${s.className} ${s.name}`)} (${Math.max(s.capacity - s.students, 0)} seats left)` }))} />
                  <TextField name="admissionNo" label="Admission number" required maxLength={40} />
                  <TextField name="admittedOn" label="Admitted on" type="date" required max={today()} defaultValue={today()} />
                </SendForm>
              </Panel>
            )}
            {open && (
              <Panel title={a.status === "offered" ? "Other steps" : "Next step"}>
                {a.status === "new" && <p className="mb-3"><ActionButton method="POST" path={`/admissions/${id}/status`} body={{ status: "review" }}>Start reviewing</ActionButton></p>}
                <div className="grid gap-1">
                  {choices.filter((c) => c.show).map((c) => (
                    <details key={c.status + a.status} name="step">
                      <summary className="disclose">{c.name}</summary>
                      <Move {...move} status={c.status} submit={c.submit} />
                    </details>
                  ))}
                </div>
                {!decide && <p className="mt-3 text-ink-soft">A School Admin or Principal offers places and turns them down.</p>}
              </Panel>
            )}
            {closed && <Panel title="This application is closed"><ActionButton method="POST" path={`/admissions/${id}/status`} body={{ status: "review" }}>Open again</ActionButton></Panel>}
            <Panel title="Add a note">
              <SendForm path={`/admissions/${id}/notes`} submit="Add note" className="grid gap-4"><TextArea name="note" label="Note" hint="The family never sees it" required rows={3} maxLength={500} className="min-h-20" /></SendForm>
            </Panel>
          </div>
        )}
      </div>
    </>
  );
}
