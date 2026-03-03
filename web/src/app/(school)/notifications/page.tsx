import type { Metadata } from "next";
import Link from "next/link";
import { ActionButton } from "@/components/action-button";
import { LocalTime } from "@/components/local-time";
import { Empty, PageHeader } from "@/components/ui/page";
import { Tag } from "@/components/ui/status";
import type { Schemas } from "@/lib/api";
import { read } from "@/lib/server";

export const metadata: Metadata = { title: "Notifications" };

export default async function Page() {
  const all = await read<Schemas["Notification"][]>("/notifications");
  return (
    <>
      <PageHeader title="Notifications" actions={all.some((n) => !n.read) && <ActionButton method="POST" path="/notifications/read">Mark all as read</ActionButton>} />
      {all.length === 0 ? <Empty title="Nothing yet">You will be told here about announcements, leave, absences and cover.</Empty> : (
        <ul className="max-w-4xl divide-y overflow-clip rounded-lg border bg-paper">
          {all.map((n) => (
            <li key={n.id}>
              <Link href={n.href} className="flex min-h-14 flex-wrap items-center gap-x-4 px-5 py-2.5 transition-colors duration-100 hover:bg-wash">
                <span className={"flex-1 basis-56 text-base " + (n.read ? "" : "font-medium")}>{n.title}</span>
                {!n.read && <Tag tone="note">New</Tag>}
                <span className="text-ink-soft"><LocalTime value={n.createdAt} /></span>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </>
  );
}
