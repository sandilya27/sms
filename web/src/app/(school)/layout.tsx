import { Shell } from "@/components/shell";
import type { Schemas } from "@/lib/api";
import { navFor } from "@/lib/nav";
import { roleNames } from "@/lib/roles";
import { getSchool, read } from "@/lib/server";

export default async function SchoolLayout({ children }: { children: React.ReactNode }) {
  const { me, school, can } = await getSchool();
  // shortcut: the count updates when a page loads or something is saved, not live. Poll or push if schools ask for it.
  const { count } = await read<Schemas["Unread"]>("/notifications/unread");
  const nav = [{ href: "/home", label: "Home" }, { href: "/notifications", label: count ? `Notifications (${count})` : "Notifications" }, ...navFor(can, school.roles)];
  return (
    <Shell colours={school.colours} title={school.name} person={me.name} detail={roleNames(school.roles)} switchable={me.schools.length > 1} nav={nav}>
      {children}
    </Shell>
  );
}
