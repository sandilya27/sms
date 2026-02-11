import type { Metadata } from "next";
import { Entry } from "@/components/entry";
import { SignOut } from "@/components/sign-out";
import { getMe } from "@/lib/server";
import { SchoolList } from "./list";

export const metadata: Metadata = { title: "Choose a school" };

export default async function Page() {
  const me = await getMe();
  const none = me.schools.length === 0;
  return (
    <Entry
      title={none ? "No school yet" : "Choose a school"}
      intro={none ? `${me.email} isn't linked to an active school. Ask your school's admin to invite this address.` : undefined}
    >
      {!none && <SchoolList schools={me.schools} />}
      <SignOut className="mt-6 underline" />
    </Entry>
  );
}
