import "server-only";
import { cookies } from "next/headers";
import { notFound, redirect } from "next/navigation";
import { cache } from "react";
import { readError, type Schemas } from "./api";

const base = process.env.API_URL ?? "http://127.0.0.1:8080";

/** Reads from the API as the signed-in person. Signed-out visitors go to the login page. */
export async function read<T>(path: string): Promise<T> {
  const res = await fetch(`${base}/api/v1${path}`, { headers: { cookie: (await cookies()).toString() }, cache: "no-store" });
  if (res.status === 401) redirect("/login");
  if (res.status === 404) notFound();
  if (!res.ok) throw await readError(res);
  return res.json();
}

export const getMe = cache(() => read<Schemas["Me"]>("/auth/me"));

/** The signed-in person and the school they are working in. */
export async function getSchool() {
  const me = await getMe();
  if (me.mustChangePassword) redirect("/change-password");
  const school = me.schools.find((s) => s.id === me.activeSchoolId);
  if (!school) redirect(me.superAdmin ? "/admin/schools" : "/choose-school");
  return { me, school, can: (permission: string) => me.permissions.includes(permission) };
}
