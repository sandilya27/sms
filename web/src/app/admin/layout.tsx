import { redirect } from "next/navigation";
import { Shell } from "@/components/shell";
import { getMe } from "@/lib/server";

const nav = [{ href: "/admin/schools", label: "Schools", icon: "schools", group: "" }, { href: "/admin/applications", label: "Applications", icon: "applications", group: "" }];

export default async function AdminLayout({ children }: { children: React.ReactNode }) {
  const me = await getMe();
  if (!me.superAdmin) redirect("/home");
  return (
    <Shell look={{ colours: "slate", menu: "dark", corners: "soft" }} title="Platform console" person={me.name} detail="Super Admin" switchable={me.schools.length > 0} nav={nav}>
      {children}
    </Shell>
  );
}
