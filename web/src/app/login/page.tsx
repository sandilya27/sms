import type { Metadata } from "next";
import { Entry } from "@/components/entry";
import { LoginForm } from "./form";

export const metadata: Metadata = { title: "Sign in" };

export default function Page() {
  return (
    <Entry title="Sign in to your school">
      <LoginForm />
    </Entry>
  );
}
