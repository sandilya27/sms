import type { Metadata } from "next";
import Link from "next/link";
import { Entry } from "@/components/entry";
import { SignOut } from "@/components/sign-out";
import { getMe } from "@/lib/server";
import { ChangePasswordForm } from "./form";

export const metadata: Metadata = { title: "Change password" };

export default async function Page() {
  const { name, mustChangePassword: first, schools, activeSchoolId } = await getMe();
  return (
    <Entry school={schools.find((s) => s.id === activeSchoolId)} title={first ? "Choose your own password" : "Change password"} intro={first ? `Welcome, ${name}. The password from your school works only once.` : undefined}>
      <ChangePasswordForm first={first} />
      <p className="mt-10 flex gap-6">{!first && <Link href="/home" className="underline">Back to your school</Link>}<SignOut className="underline" /></p>
    </Entry>
  );
}
