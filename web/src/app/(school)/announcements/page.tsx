import type { Metadata } from "next";
import { ActionButton } from "@/components/action-button";
import { LocalTime } from "@/components/local-time";
import { Pager } from "@/components/people-list";
import { Empty, PageHeader } from "@/components/ui/page";
import type { Schemas } from "@/lib/api";
import { className } from "@/lib/format";
import { getSchool, read } from "@/lib/server";
import { openSections } from "../students/fields";
import { AnnouncementForm } from "./form";

export const metadata: Metadata = { title: "Announcements" };

const audience = (a: Schemas["Announcement"]) => ({ everyone: "everyone", staff: "staff", families: "parents and students", section: className(a.section) })[a.audience];

export default async function Page({ searchParams }: PageProps<"/announcements">) {
  const page = String(Number((await searchParams).page) || 1);
  const { can } = await getSchool();
  const manage = can("announcements:manage");
  const { total, announcements } = await read<Schemas["AnnouncementPage"]>(`/announcements?page=${page}`);
  return (
    <>
      <PageHeader title="Announcements" />
      <div className="grid gap-12 xl:grid-cols-[minmax(0,1fr)_20rem]">
        <section>
          {announcements.length === 0 && <Empty title="No announcements yet">{manage ? "Post the first one. Its readers are notified at once." : "News from the school appears here."}</Empty>}
          {announcements.map((a) => (
            <article key={a.id} className="border-t border-rule py-5 first:border-t-2 first:border-ink">
              <h2 className="text-lg font-semibold">{a.title}</h2>
              <p className="text-ink-soft"><LocalTime value={a.createdAt} />, {a.author}, for {audience(a)}{a.emailed && ", also by email"}</p>
              <p className="mt-2 max-w-[65ch] text-base break-words whitespace-pre-line">{a.body}</p>
              {manage && <div className="mt-3"><ActionButton method="DELETE" path={`/announcements/${a.id}`} confirm={a.emailed ? "Remove it here? Emails already sent stay sent." : "Remove this announcement?"} danger>Remove</ActionButton></div>}
            </article>
          ))}
          <Pager path="/announcements" query={{ page }} total={total} />
        </section>
        {manage && <section><h2 className="mb-4 text-lg font-semibold">New announcement</h2><AnnouncementForm sections={await openSections()} /></section>}
      </div>
    </>
  );
}
