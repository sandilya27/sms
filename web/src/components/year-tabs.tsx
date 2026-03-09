import Link from "next/link";
import type { Schemas } from "@/lib/api";
import { cn } from "@/lib/utils";

/** Switches a page between academic years, kept in the address. */
export function YearTabs({ years, current, path }: { years: Schemas["AcademicYear"][]; current: string; path: string }) {
  return (
    <nav aria-label="Year" className="mb-4 flex w-fit flex-wrap gap-1 rounded-md bg-school-wash p-1">
      {years.map((y) => (
        <Link key={y.id} href={`${path}?year=${y.id}`} aria-current={y.id === current ? "page" : undefined} className={cn("rounded-sm px-3 py-1.5 font-medium", y.id === current ? "bg-paper text-school inset-ring inset-ring-rule" : "text-ink-soft hover:text-ink")}>{y.name}</Link>
      ))}
    </nav>
  );
}
