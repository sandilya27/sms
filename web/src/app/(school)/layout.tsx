import { Shell } from "@/components/shell";
import { roleNames } from "@/lib/roles";
import { getSchool } from "@/lib/server";

export default async function SchoolLayout({ children }: { children: React.ReactNode }) {
  const { me, school, can } = await getSchool();
  const nav = [
    { href: "/home", label: "Home", show: true },
    { href: "/academic-years", label: "Academic years", show: can("academic_years:read") },
    { href: "/audit-log", label: "Audit log", show: can("audit_logs:read") },
  ].filter((item) => item.show);
  return (
    <Shell colours={school.colours} title={school.name} person={me.name} detail={roleNames(school.roles)} switchable={me.schools.length > 1} nav={nav}>
      {children}
    </Shell>
  );
}
