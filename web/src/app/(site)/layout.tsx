import type { Metadata } from "next";
import Link from "next/link";
import { SiteLook } from "@/components/site";
import { buttonVariants } from "@/components/ui/button";

export const metadata: Metadata = { metadataBase: new URL(process.env.WEB_ORIGIN ?? "http://localhost:3000") };

const links = [["/features", "Features"], ["/security", "Safety"]] as const;
const link = "inline-flex min-h-11 items-center font-medium hover:underline";

export default function SiteLayout({ children }: LayoutProps<"/">) {
  return (
    <SiteLook>
      <a href="#main" className="sr-only rounded-md bg-paper p-3 focus:not-sr-only focus:absolute focus:z-10">Skip to the page</a>
      <header className="border-b bg-paper">
        <nav aria-label="Main" className="mx-auto flex max-w-6xl flex-wrap items-center gap-x-5 px-5 py-2.5 text-sm sm:gap-x-8 sm:px-8">
          <Link href="/" className="mr-auto inline-flex min-h-11 items-center text-lg font-semibold tracking-[-0.02em]">School ERP</Link>
          {links.map(([href, name]) => <Link key={href} href={href} className={link}>{name}</Link>)}
          {/* Goes to the sign-in page if nobody is signed in. */}
          <a href="/home" className={link}>Sign in</a>
          <Link href="/apply" className={buttonVariants({ className: "max-sm:hidden" })}>Apply for your school</Link>
        </nav>
      </header>
      <main id="main">{children}</main>
      <footer className="border-t bg-wash">
        <div className="mx-auto flex max-w-6xl flex-wrap items-center gap-x-8 gap-y-1 px-5 py-6 text-sm text-ink-soft sm:px-8">
          <p className="mr-auto">School ERP, for schools in India</p>
          {[...links, ["/apply", "Apply for your school"]].map(([href, name]) => <Link key={href} href={href} className={link}>{name}</Link>)}
        </div>
      </footer>
    </SiteLook>
  );
}
