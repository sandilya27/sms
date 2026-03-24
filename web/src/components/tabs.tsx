import Link from "next/link";
import { cn } from "@/lib/utils";

/** The pages of one part of the menu, as [address, name]. */
export function Tabs({ label, tabs, current }: { label: string; tabs: [string, string][]; current: string }) {
  return (
    <nav aria-label={label} className="-mx-1 mb-5 overflow-x-auto border-b px-1">
      <ul className="flex gap-3.5 max-sm:text-xs sm:gap-6">
        {tabs.map(([href, name]) => (
          <li key={href}><Link href={href} aria-current={href === current ? "page" : undefined} className={cn("-mb-px flex min-h-11 items-center border-b-2 font-medium whitespace-nowrap", href === current ? "border-school text-school" : "border-transparent text-ink-soft hover:text-ink")}>{name}</Link></li>
        ))}
      </ul>
    </nav>
  );
}
