import type { Metadata } from "next";
import { Invitation } from "./invitation";

export const metadata: Metadata = { title: "Your invitation" };

export default function Page() {
  return <Invitation />;
}
