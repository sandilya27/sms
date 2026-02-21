import { redirect } from "next/navigation";
import { Shell } from "@/components/shell";
import { getMe } from "@/lib/server";

export default async function AdminLayout({ children }: { children: React.ReactNode }) {
  const me = await getMe();
  if (!me.superAdmin) redirect("/home");
  return (
    <Shell colours="slate" title="Platform console" person={me.name} detail="Super Admin" switchable={me.schools.length > 0} nav={[{ href: "/admin/schools", label: "Schools" }, { href: "/admin/applications", label: "Applications" }]}>
      {children}
    </Shell>
  );
}
