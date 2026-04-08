"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { Avatar, Crest } from "@/components/crest";
import {
  BedIcon, BellIcon, BooksIcon, BuildingsIcon, BusIcon, CalendarBlankIcon, CalendarCheckIcon, CalendarDotsIcon, CaretUpDownIcon, ChartBarIcon, ChalkboardTeacherIcon, ClockCounterClockwiseIcon,
  ExamIcon, GearSixIcon, HouseIcon, IdentificationCardIcon, KeyIcon, ListIcon, MagnifyingGlassIcon, MegaphoneIcon, MoneyWavyIcon, PaletteIcon, ReceiptIcon, StudentIcon, TrayIcon, UmbrellaIcon, UserPlusIcon, WalletIcon, XIcon,
} from "@/components/icons";
import { SignOut } from "@/components/sign-out";
import { Input } from "@/components/ui/input";
import { type Look, lookOf } from "@/lib/look";
import type { NavItem } from "@/lib/nav";
import { cn } from "@/lib/utils";

const icons: Record<string, typeof HouseIcon> = {
  home: HouseIcon, students: StudentIcon, staff: IdentificationCardIcon, classes: ChalkboardTeacherIcon, attendance: CalendarCheckIcon, timetable: CalendarDotsIcon,
  exams: ExamIcon, fees: ReceiptIcon, leave: UmbrellaIcon, announcements: MegaphoneIcon, years: CalendarBlankIcon, accounts: KeyIcon, branding: PaletteIcon, settings: GearSixIcon,
  log: ClockCounterClockwiseIcon, schools: BuildingsIcon, applications: TrayIcon, admissions: UserPlusIcon, payroll: WalletIcon, payslips: MoneyWavyIcon, library: BooksIcon, transport: BusIcon, hostel: BedIcon, reports: ChartBarIcon,
};

/** The frame around every signed-in page, dressed in the school's look. */
export function Shell({ look, title, person, detail, switchable, unread, search, nav, children }: {
  look: Look;
  title: string;
  person: string;
  detail: string;
  switchable?: boolean;
  /** Unread notifications. Left out where there are none to show. */
  unread?: number;
  /** Show the student search. */
  search?: boolean;
  nav: NavItem[];
  children: React.ReactNode;
}) {
  const path = usePathname();
  const isCurrent = (href: string) => path === href || path.startsWith(href + "/") || (href === "/timetable/mine" && path.startsWith("/timetable")) || (href === "/fees" && path.startsWith("/invoices/")) || (href === "/payroll" && path.startsWith("/payslips"));
  const groups = [...new Set(nav.map((n) => n.group))];
  const brand = (
    <div className="flex items-center gap-3">
      <Crest name={title} colours={look.colours} logo={look.logo} className="size-11" />
      <div className="min-w-0">
        <p className="text-base leading-tight font-semibold text-balance text-menu-strong">{title}</p>
        {look.motto && <p className="mt-0.5 truncate text-xs text-menu-ink">{look.motto}</p>}
      </div>
    </div>
  );
  const menu = (
    <nav aria-label="Main" className="grid gap-5">
      {groups.map((g) => (
        <div key={g} role="group" aria-label={g || "Start"}>
          {g && <p aria-hidden className="mb-1 px-3 text-xs text-menu-ink">{g}</p>}
          <ul className="grid gap-0.5">
            {nav.filter((n) => n.group === g).map((n) => {
              const Icon = icons[n.icon], on = isCurrent(n.href);
              return (
                <li key={n.href}>
                  <Link href={n.href} aria-current={on ? "page" : undefined} className={cn("flex min-h-9 items-center gap-3 rounded-md px-3 text-sm font-medium transition-colors duration-150 pointer-coarse:min-h-11", on ? "bg-menu-on text-menu-on-ink" : "text-menu-ink hover:bg-menu-hover hover:text-menu-strong")}>
                    <Icon aria-hidden weight={on ? "fill" : "regular"} className="size-5 shrink-0" />{n.label}
                  </Link>
                </li>
              );
            })}
          </ul>
        </div>
      ))}
    </nav>
  );
  const account = (
    <>
      {switchable && <Link href="/choose-school" className="flex min-h-10 items-center rounded-md px-3 hover:bg-wash">Switch school</Link>}
      <Link href="/change-password" className="flex min-h-10 items-center rounded-md px-3 hover:bg-wash">Change password</Link>
      <SignOut className="flex min-h-10 w-full items-center rounded-md px-3 hover:bg-wash" />
    </>
  );
  const tabs = nav.slice(0, 1).concat(nav.filter((n) => ["students", "attendance", "timetable", "leave", "schools", "applications"].includes(n.icon)).slice(0, 3));

  return (
    <div {...lookOf(look)} className="min-h-dvh bg-canvas text-ink lg:grid lg:grid-cols-[16.5rem_minmax(0,1fr)]">
      <a href="#page" className="sr-only z-20 rounded-md bg-ink px-4 py-2 text-paper focus:not-sr-only focus:absolute focus:top-2 focus:left-2">Skip to page</a>

      <div className="on-menu hidden border-r border-menu-line bg-menu print:hidden! lg:sticky lg:top-0 lg:flex lg:h-dvh lg:flex-col">
        <div className="px-5 pt-5 pb-6">{brand}</div>
        <div className="flex-1 overflow-y-auto px-3 pb-6">{menu}</div>
      </div>

      <div className="min-w-0">
        <header className="sticky top-0 z-10 flex h-16 items-center gap-2 border-b bg-paper px-4 sm:px-8 print:hidden">
          <Link href={nav[0].href} className="flex min-w-0 flex-1 items-center gap-2.5 lg:hidden">
            <Crest name={title} colours={look.colours} logo={look.logo} className="size-9" />
            <span className="truncate text-base font-semibold">{title}</span>
          </Link>
          <div className="hidden flex-1 lg:block">
            {search && (
              <form role="search" action="/students" className="relative max-w-sm">
                <MagnifyingGlassIcon aria-hidden className="absolute top-2.5 left-3 size-4 text-ink-soft" />
                <Input name="search" type="search" aria-label="Find a student" placeholder="Find a student by name or number" maxLength={100} className="border-transparent bg-wash pl-9" />
              </form>
            )}
          </div>
          {unread !== undefined && (
            <Link href="/notifications" className="relative grid size-10 place-items-center rounded-md hover:bg-wash" aria-label={unread ? `Notifications, ${unread} unread` : "Notifications"}>
              <BellIcon aria-hidden weight={isCurrent("/notifications") ? "fill" : "regular"} className="size-5.5" />
              {unread > 0 && <span aria-hidden className="absolute top-0.5 right-0 grid h-4.5 min-w-4.5 place-items-center rounded-full bg-bad px-1 text-[0.6875rem] font-semibold text-paper ring-2 ring-paper">{unread > 99 ? "99+" : unread}</span>}
            </Link>
          )}
          <button type="button" popoverTarget="account" aria-label={`Account: ${person}, ${detail}`} className="hidden cursor-pointer items-center gap-2.5 rounded-md py-1.5 pr-2 pl-1.5 text-left hover:bg-wash lg:flex">
            <Avatar name={person} className="size-9 text-xs" />
            <span aria-hidden className="leading-tight"><span className="block font-medium">{person}</span><span className="block text-xs text-ink-soft">{detail}</span></span>
            <CaretUpDownIcon aria-hidden className="size-4 text-ink-soft" />
          </button>
          <div key={path} id="account" popover="auto" className="fixed inset-auto top-15 right-8 w-56 rounded-lg border bg-paper p-1.5 text-ink shadow-float">{account}</div>
        </header>

        <main id="page" className="mx-auto w-full max-w-[84rem] px-4 pt-6 pb-28 sm:px-8 lg:pt-8 lg:pb-16 print:p-0">{children}</main>
      </div>

      <nav aria-label="Quick" className="fixed inset-x-0 bottom-0 z-10 grid auto-cols-fr grid-flow-col border-t bg-paper pb-[env(safe-area-inset-bottom)] lg:hidden print:hidden">
        {tabs.map((n) => {
          const Icon = icons[n.icon], on = isCurrent(n.href);
          return (
            <Link key={n.href} href={n.href} aria-current={on ? "page" : undefined} className={cn("grid h-16 min-w-0 content-center justify-items-center gap-1 text-[0.6875rem] font-medium", on ? "text-school" : "text-ink-soft")}>
              <Icon aria-hidden weight={on ? "fill" : "regular"} className="size-6" /><span className="max-w-full truncate">{n.label}</span>
            </Link>
          );
        })}
        <button type="button" popoverTarget="menu" className="grid h-16 cursor-pointer content-center justify-items-center gap-1 text-[0.6875rem] font-medium text-ink-soft"><ListIcon aria-hidden className="size-6" />Menu</button>
      </nav>
      <div key={path} id="menu" popover="auto" className="on-menu fixed inset-0 h-dvh max-h-none w-full max-w-none overflow-y-auto border-0 bg-menu p-5 text-menu-strong transition-[opacity,translate] duration-200 ease-out starting:translate-y-3 starting:opacity-0 lg:hidden">
        <div className="mb-6 flex items-start justify-between gap-4">
          {brand}
          <button type="button" popoverTarget="menu" popoverTargetAction="hide" aria-label="Close menu" className="grid size-11 shrink-0 cursor-pointer place-items-center rounded-md hover:bg-menu-hover"><XIcon aria-hidden className="size-5" /></button>
        </div>
        {menu}
        <div className="mt-6 rounded-lg border bg-paper p-1.5 text-ink">
          <div className="flex items-center gap-3 px-3 py-2"><Avatar name={person} className="size-10 text-sm" /><p><span className="block font-medium">{person}</span><span className="text-xs text-ink-soft">{detail}</span></p></div>
          {account}
        </div>
      </div>
    </div>
  );
}
