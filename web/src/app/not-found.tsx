import Link from "next/link";
import { buttonVariants } from "@/components/ui/button";
import { Entry } from "@/components/entry";

export default function NotFound() {
  return (
    <Entry title="Page not found" intro="Check the address. If your school gave it to you, ask them for it again.">
      <Link href="/login" className={buttonVariants({ size: "lg" })}>Go to sign in</Link>
    </Entry>
  );
}
