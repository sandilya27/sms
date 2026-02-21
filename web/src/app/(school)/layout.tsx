import { Shell } from "@/components/shell";
import { navFor } from "@/lib/nav";
import { roleNames } from "@/lib/roles";
import { getSchool } from "@/lib/server";

export default async function SchoolLayout({ children }: { children: React.ReactNode }) {
  const { me, school, can } = await getSchool();
  const nav = [{ href: "/home", label: "Home" }, ...navFor(can, school.roles)];
  return (
    <Shell colours={school.colours} title={school.name} person={me.name} detail={roleNames(school.roles)} switchable={me.schools.length > 1} nav={nav}>
      {children}
    </Shell>
  );
}
