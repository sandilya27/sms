import { redirect } from "next/navigation";

// The public website arrives with the pilot.
export default function Page() {
  redirect("/home");
}
