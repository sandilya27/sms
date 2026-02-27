import type { Metadata } from "next";
import Link from "next/link";
import { ActionButton } from "@/components/action-button";
import { Details } from "@/components/people-list";
import { SelectField, SendForm, TextField } from "@/components/send-form";
import { StudentLogins } from "@/components/student-logins";
import { buttonVariants } from "@/components/ui/button";
import { PageHeader } from "@/components/ui/page";
import { Tag } from "@/components/ui/status";
import type { Schemas } from "@/lib/api";
import { className, showDate, showPhone, today } from "@/lib/format";
import { getSchool, read } from "@/lib/server";
import { openSections, StudentFields } from "../fields";

export const metadata: Metadata = { title: "Student" };

const relations = ["Mother", "Father", "Guardian"].map((r) => ({ value: r.toLowerCase(), label: r }));

function GuardianFields({ g }: { g?: Schemas["Guardian"] }) {
  return (
    <>
      <TextField name="name" label="Name" required maxLength={120} defaultValue={g?.name} />
      <SelectField name="relation" label="Relation" options={relations} defaultValue={g?.relation} />
      <TextField name="phone" label="Mobile number" type="tel" required maxLength={20} defaultValue={g && showPhone(g.phone)} />
      <TextField name="email" label="Email" type="email" hint="Needed to invite them" maxLength={254} defaultValue={g?.email} />
    </>
  );
}

export default async function Page({ params }: PageProps<"/students/[id]">) {
  const { id } = await params;
  const { can } = await getSchool();
  const manage = can("students:manage");
  const s = await read<Schemas["Student"]>(`/students/${id}`);
  const now = s.enrollments.find((e) => e.open);
  return (
    <>
      <PageHeader title={s.name} actions={
        <div className="flex flex-wrap items-center gap-2">
          {s.leftOn && <Tag tone="warn">{`Left on ${showDate(s.leftOn)}`}</Tag>}
          {can("attendance:read") && <Link href={`/students/${id}/attendance`} className={buttonVariants({ variant: "outline" })}>Attendance</Link>}
          {can("leave:request") && !s.leftOn && <Link href={`/leave/new?student=${id}`} className={buttonVariants({ variant: "outline" })}>Ask for leave</Link>}
        </div>
      }>
        {`Admission no ${s.admissionNo}. ${now ? className(now.section) : "Not in a class"}.`}
      </PageHeader>
      <div className="grid gap-12 xl:grid-cols-[minmax(0,1fr)_24rem]">
        <section>
          <h2 className="mb-4 text-lg font-semibold">Details</h2>
          {manage ? (
            <SendForm method="PUT" path={`/students/${id}`} submit="Save details" done="Saved." className="grid max-w-2xl gap-x-6 gap-y-5 sm:grid-cols-2">
              <StudentFields student={s} />
              <TextField name="leftOn" label="Left on" type="date" hint="Leave empty while they study here. This frees their seat." max={today()} defaultValue={s.leftOn} />
              <span className="hidden sm:block" />
            </SendForm>
          ) : (
            <Details items={[["Date of birth", showDate(s.dateOfBirth)], ["Gender", s.gender[0].toUpperCase() + s.gender.slice(1)], ["Admitted on", showDate(s.admittedOn)], ["Address", s.address]]} />
          )}
        </section>
        <div className="grid content-start gap-10">
          <section>
            <h2 className="border-b-2 border-ink pb-2 text-lg font-semibold">Classes</h2>
            {s.enrollments.length === 0 && <p className="border-b border-rule py-3 text-ink-soft">Not placed in a class yet.</p>}
            <ul>
              {s.enrollments.map((e) => (
                <li key={e.sectionId} className="flex justify-between border-b border-rule py-2"><span className="font-semibold">{className(e.section)}</span><span className="text-ink-soft">{e.year}</span></li>
              ))}
            </ul>
            {manage && !s.leftOn && <Place id={id} current={now?.sectionId} />}
          </section>
          <section>
            <h2 className="border-b-2 border-ink pb-2 text-lg font-semibold">Guardians</h2>
            {s.guardians.length === 0 && <p className="border-b border-rule py-3 text-ink-soft">Nobody is recorded yet.</p>}
            <ul>
              {s.guardians.map((g) => (
                <li key={g.id} className="grid gap-2 border-b border-rule py-3">
                  <div className="flex flex-wrap justify-between gap-x-4">
                    <span className="font-semibold">{g.name}</span>
                    <span className="text-ink-soft">{relations.find((r) => r.value === g.relation)?.label}</span>
                  </div>
                  {g.phone ? <a href={`tel:${g.phone}`} className="w-fit underline">{showPhone(g.phone)}</a> : <span className="text-ink-soft">No mobile number</span>}
                  {g.email && <span className="break-all">{g.email}</span>}
                  {manage && (
                    <>
                      <div className="flex flex-wrap items-center gap-2">
                        {g.canSignIn ? <Tag tone="good">Can sign in</Tag> : can("roles:manage") && g.email && (
                          <ActionButton method="POST" path={`/guardians/${g.id}/invitation`} done="Invitation sent.">{g.invited ? "Send invitation again" : "Invite to sign in"}</ActionButton>
                        )}
                        <ActionButton method="DELETE" path={`/students/${id}/guardians/${g.id}`} confirm={`Remove ${g.name} from ${s.name}?`} danger>Remove</ActionButton>
                      </div>
                      <details>
                        <summary className="w-fit cursor-pointer underline">Edit</summary>
                        <SendForm key={g.phone + g.email + g.name + g.relation} method="PUT" path={`/students/${id}/guardians/${g.id}`} submit="Save guardian" className="mt-4 grid gap-4"><GuardianFields g={g} /></SendForm>
                      </details>
                    </>
                  )}
                </li>
              ))}
            </ul>
            {manage && (
              <details className="mt-4" open={s.guardians.length === 0}>
                <summary className="w-fit cursor-pointer font-semibold underline">Add a guardian</summary>
                <SendForm path={`/students/${id}/guardians`} submit="Add guardian" done="Guardian added." className="mt-4 grid gap-4"><GuardianFields /></SendForm>
              </details>
            )}
          </section>
          {manage && !s.leftOn && (
            <section>
              <h2 className="border-b-2 border-ink pb-2 text-lg font-semibold">Student sign-in</h2>
              <p className="my-3 text-ink-soft">{s.canSignIn ? "This student can sign in. A new password signs them out everywhere." : "For students without an email address."}</p>
              <StudentLogins path={`/students/${id}/login`}>{s.canSignIn ? "New password" : "Create sign-in"}</StudentLogins>
            </section>
          )}
        </div>
      </div>
    </>
  );
}

async function Place({ id, current }: { id: string; current?: string }) {
  const sections = await openSections();
  if (sections.length === 0) return <p className="mt-4 text-ink-soft">Add sections under Classes to place students.</p>;
  return (
    <SendForm key={current} method="PUT" path={`/students/${id}/section`} submit={current ? "Move" : "Place in class"} className="mt-4 grid gap-4">
      <SelectField name="sectionId" label={current ? "Move to" : "Class"} required defaultValue={current} options={sections} />
    </SendForm>
  );
}
