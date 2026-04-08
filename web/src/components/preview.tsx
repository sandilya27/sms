import { Avatar, Crest } from "@/components/crest";
import { BellIcon, CalendarCheckIcon, CalendarDotsIcon, ExamIcon, HouseIcon, ReceiptIcon, StudentIcon } from "@/components/icons";
import { Tag } from "@/components/ui/status";
import { type Look, lookOf } from "@/lib/look";
import { cn } from "@/lib/utils";

/** A small copy of the app, dressed in the look being chosen. The names in it are made up. */
export function Preview({ name, look }: { name: string; look: Look }) {
  return (
    <figure>
      <div aria-hidden {...lookOf(look)} className="grid grid-cols-[8.5rem_minmax(0,1fr)] overflow-hidden rounded-lg border bg-canvas text-xs text-ink">
        <div className="border-r border-menu-line bg-menu p-3 text-menu-ink">
          <Crest name={name} colours={look.colours} logo={look.logo} className="size-9" />
          <p className="mt-2 leading-tight font-semibold text-menu-strong">{name}</p>
          {look.motto && <p className="mt-0.5 leading-snug">{look.motto}</p>}
          <ul className="mt-4 grid gap-0.5 font-medium">
            <li className="flex h-7 items-center gap-2 rounded-md bg-menu-on px-2 text-menu-on-ink"><HouseIcon weight="fill" className="size-4" />Home</li>
            <li className="flex h-7 items-center gap-2 px-2"><StudentIcon className="size-4" />Students</li>
            <li className="flex h-7 items-center gap-2 px-2"><CalendarCheckIcon className="size-4" />Attendance</li>
            <li className="flex h-7 items-center gap-2 px-2"><CalendarDotsIcon className="size-4" />Timetable</li>
            <li className="flex h-7 items-center gap-2 px-2"><ExamIcon className="size-4" />Exams</li>
            <li className="flex h-7 items-center gap-2 px-2"><ReceiptIcon className="size-4" />Fees</li>
          </ul>
        </div>
        <div>
          <div className="flex h-11 items-center justify-end gap-2 border-b bg-paper px-3"><BellIcon className="size-4.5" /><Avatar name="Kavita Menon" className="size-7 text-[0.6875rem]" /></div>
          <div className="grid gap-3 p-3">
            <div className="rounded-lg bg-school-deep p-3 text-white">
              <p className="font-semibold">Attendance</p>
              <div className="mt-2 flex h-9 items-end gap-1">{[4, 7, 3, 5, 9, 4, 6].map((n, i) => <span key={i} style={{ height: `${n * 11}%` }} className={cn("flex-1 rounded-t-[2px]", i === 6 ? "bg-white" : "bg-white/38")} />)}</div>
            </div>
            <div className="divide-y rounded-lg border bg-paper">
              <p className="flex items-center justify-between px-3 py-2"><span className="font-medium">Class 5 A</span><Tag tone="good">Taken</Tag></p>
              <p className="flex items-center justify-between px-3 py-2"><span className="font-medium">Class 5 B</span><Tag tone="warn">To take</Tag></p>
              <p className="flex items-center justify-between px-3 py-2"><span className="font-medium">Class 6 A</span><Tag tone="good">Taken</Tag></p>
            </div>
            <span className="w-fit rounded-md bg-school px-3 py-2 font-medium text-white">Save attendance</span>
          </div>
        </div>
      </div>
      <figcaption className="mt-2 text-xs text-ink-soft">Preview, with sample content</figcaption>
    </figure>
  );
}
