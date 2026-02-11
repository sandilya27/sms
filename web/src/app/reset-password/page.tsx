import type { Metadata } from "next";
import { Entry } from "@/components/entry";
import { ResetForm } from "./form";

export const metadata: Metadata = { title: "Choose a new password" };

export default function Page() {
  return (
    <Entry title="Choose a new password" intro="This signs you out everywhere else.">
      <ResetForm />
    </Entry>
  );
}
