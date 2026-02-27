"use client";

import { Menu } from "lucide-react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { SignOut } from "@/components/sign-out";
import { cn } from "@/lib/utils";

export type NavItem = { href: string; label: string };

/**
 * The frame around every signed-in page. It wears the school's colours; the page
 * itself stays white. The selected item is a tab joined to the page.
 */
export function Shell({ colours, title, person, detail, switchable, nav, children }: {
  colours: string;
  title: string;
  person: string;
  detail: string;
  switchable?: boolean;
  nav: NavItem[];
  children: React.ReactNode;
}) {
  const path = usePathname();
  const links = nav.map((item) => {
    const current = path === item.href || path.startsWith(item.href + "/");
    return (
      <li key={item.href}>
        <Link
          href={item.href}
          aria-current={current ? "page" : undefined}
          className={cn(
            "flex min-h-10 items-center rounded-l-md px-3 text-base transition-colors duration-150 pointer-coarse:min-h-11",
            current ? "bg-paper font-bold text-ink" : "text-white hover:bg-white/12",
          )}
        >
          {item.label}
        </Link>
      </li>
    );
  });
  const account = (
    <div className="text-white">
      <p className="font-semibold">{person}</p>
      <p className="text-white/85">{detail}</p>
      <p className="mt-2 flex flex-wrap gap-x-4">
        {switchable && <Link href="/choose-school" className="underline">Switch school</Link>}
        <Link href="/change-password" className="underline">Password</Link>
        <SignOut className="underline" />
      </p>
    </div>
  );

  return (
    <div data-colours={colours} className="lg:grid lg:min-h-dvh lg:grid-cols-[16rem_minmax(0,1fr)]">
      <a href="#page" className="sr-only z-10 bg-ink px-4 py-2 text-paper focus:not-sr-only focus:absolute">Skip to page</a>

      <div className="on-school hidden bg-school print:hidden! lg:sticky lg:top-0 lg:flex lg:h-dvh">
        <Stripes />
        <div className="flex min-w-0 flex-1 flex-col overflow-y-auto pt-7 pl-4">
          <p className="pr-4 pl-3 text-lg leading-tight font-bold text-balance text-white">{title}</p>
          <nav aria-label="Main" className="mt-8 flex-1"><ul className="grid gap-0.5">{links}</ul></nav>
          <div className="px-3 pt-6 pb-6">{account}</div>
        </div>
      </div>

      <details key={path} className="on-school bg-school lg:hidden print:hidden">
        <summary className="flex min-h-14 cursor-pointer list-none items-center gap-3 border-b-4 border-stripe px-4 text-white [&::-webkit-details-marker]:hidden">
          <span className="flex-1 truncate text-lg font-bold">{title}</span>
          <Menu aria-hidden className="size-6" /><span className="sr-only">Menu</span>
        </summary>
        <nav aria-label="Main" className="pt-3 pl-3"><ul className="grid gap-0.5">{links}</ul></nav>
        <div className="p-6">{account}</div>
      </details>

      <main id="page" className="w-full max-w-6xl px-4 py-8 sm:px-8 lg:px-12 lg:py-10">{children}</main>
    </div>
  );
}

function Stripes() {
  return (
    <div aria-hidden className="flex shrink-0 gap-1 pl-2">
      <span className="w-2 bg-stripe" /><span className="w-0.5 bg-stripe" />
    </div>
  );
}
