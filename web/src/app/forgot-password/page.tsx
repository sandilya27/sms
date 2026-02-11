import type { Metadata } from "next";
import { Entry } from "@/components/entry";
import { ForgotForm } from "./form";

export const metadata: Metadata = { title: "Forgot password" };

export default function Page() {
  return (
    <Entry title="Reset your password" intro="Enter the email you sign in with. We'll send a link to choose a new password.">
      <ForgotForm />
    </Entry>
  );
}
