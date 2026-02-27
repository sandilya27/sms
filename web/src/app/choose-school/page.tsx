import type { Metadata } from "next";
import { redirect } from "next/navigation";
import { Entry } from "@/components/entry";
import { SignOut } from "@/components/sign-out";
import { getMe } from "@/lib/server";
import { SchoolList } from "./list";

export const metadata: Metadata = { title: "Choose a school" };

export default async function Page() {
  const me = await getMe();
  if (me.mustChangePassword) redirect("/change-password");
  const none = me.schools.length === 0;
  return (
    <Entry
      title={none ? "No school yet" : "Choose a school"}
      intro={none ? me.email ? `${me.email} isn't linked to an active school. Ask your school's admin to invite this address.` : "Your account isn't linked to an active school. Ask your school office." : undefined}
    >
      {!none && <SchoolList schools={me.schools} />}
      <SignOut className="mt-6 underline" />
    </Entry>
  );
}
