import { notFound, redirect } from "next/navigation";
import { reportsFor } from "@/components/reports";
import { getSchool } from "@/lib/server";

export default async function Page() {
  const first = reportsFor((await getSchool()).can)[0];
  if (!first) notFound();
  redirect(first[0]);
}
