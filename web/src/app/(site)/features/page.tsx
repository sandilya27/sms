import type { Metadata } from "next";
import Link from "next/link";
import { buttonVariants } from "@/components/ui/button";

export const metadata: Metadata = {
  title: "Features",
  description: "Everything School ERP does: students, attendance, timetable, exams, fees, admissions, payroll, library, transport, hostel and reports.",
  alternates: { canonical: "/features" },
};

const groups = [
  ["School day", [
    ["Attendance", "Once a day or in every period. Late arrivals, absences excused by approved leave, a monthly register, and attendance for staff."],
    ["Timetable", "A week for each class and each teacher. It stops a teacher being in two places, and finds cover when someone is away."],
    ["Exams", "Papers and dates for each class, written and internal marks, your own grades and pass mark, remarks, and report cards as PDFs with your logo."],
    ["Leave", "Students, parents and staff ask here. Someone with the right role approves or declines, with a note."],
    ["Announcements", "To everyone, to staff, to families or to one class. In the app, and by email if you choose."],
  ]],
  ["People", [
    ["Students and families", "Records, guardians, siblings under one parent login, and a new class each year with places limited to the room."],
    ["Staff", "Records, classes and subjects taught, salary and leave."],
    ["Sign-in", "Email for staff and parents. School code and admission number for students without one."],
    ["Moving in", "Bring students and staff from a CSV file. Columns and class names from older software are matched for you."],
    ["Year end", "Move whole classes up, hold back those who stay, and mark those who leave."],
  ]],
  ["Office", [
    ["Fees", "Amounts for each class, invoices for a whole year at once, extra charges, concessions a second person approves, refunds, receipts and reminders."],
    ["Online payment", "Families pay by UPI, card or net banking into your own Razorpay account."],
    ["Admissions", "An application form on your school's own page, interviews, waiting list, offers, free seats, and enrolment in one step."],
    ["Payroll", "A salary for each person, unpaid days taken off, approval by a second person, PDF payslips, and a file for the bank."],
    ["Reports", "Attendance by class and who is falling behind, fees billed and collected by class and month, results by class and subject. All download for a spreadsheet."],
  ]],
  ["Facilities", [
    ["Library", "A number for each copy, a desk for lending and returning, renewals, and an overdue list with reminders."],
    ["Transport", "Routes, stops, times, vehicle and driver, and a seat for each student that never exceeds the bus."],
    ["Hostel", "Rooms and beds that can't be overfilled, with a record of who stayed where."],
  ]],
  ["Your school's own", [
    ["Branding", "Logo, any colour, motto, menu and corner style. Report cards and receipts carry them too."],
    ["Sign-in page", "An address of your own to share with families and staff."],
    ["Handing over", "When the person in charge changes, they pass the school on by email. Their access as admin ends when the new person accepts."],
  ]],
] as const;

const id = (name: string) => name.toLowerCase().replace(/[^a-z]+/g, "-");

export default function Page() {
  return (
    <div className="mx-auto max-w-6xl px-5 py-14 sm:px-8 lg:py-20">
      <h1 className="max-w-[16ch] text-[clamp(2.25rem,5vw,3.5rem)] leading-[1.05] font-semibold tracking-[-0.035em]">Everything it does</h1>
      <p className="mt-4 max-w-[56ch] text-lg text-ink-soft">All of this is built and part of the product. If something you need is not listed, it isn&apos;t there yet.</p>
      <div className="mt-12 grid gap-x-16 gap-y-10 lg:grid-cols-[12rem_minmax(0,1fr)]">
        <nav aria-label="On this page" className="max-lg:hidden"><ul className="sticky top-8 grid">{groups.map(([name]) => <li key={name}><a href={`#${id(name)}`} className="inline-flex min-h-10 items-center font-medium text-ink-soft hover:text-school hover:underline">{name}</a></li>)}</ul></nav>
        <div className="grid gap-16">
          {groups.map(([name, items]) => (
            <section key={name} id={id(name)} className="scroll-mt-8">
              <h2 className="border-b-2 border-school pb-3 text-2xl font-semibold tracking-[-0.022em]">{name}</h2>
              <dl>{items.map(([what, text]) => <div key={what} className="grid gap-x-8 gap-y-1 border-b py-4 sm:grid-cols-[12rem_minmax(0,1fr)]"><dt className="font-semibold">{what}</dt><dd className="max-w-[62ch] text-ink-soft">{text}</dd></div>)}</dl>
            </section>
          ))}
          <p><Link href="/apply" className={buttonVariants({ size: "lg" })}>Apply for your school</Link></p>
        </div>
      </div>
    </div>
  );
}
