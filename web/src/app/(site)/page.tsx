import type { Metadata } from "next";
import Link from "next/link";
import { SchoolName, TryIt, TryPreview } from "@/components/site";
import { cn } from "@/lib/utils";
import { BusStops, Cover, Invoice, Marks, Register, Report } from "./samples";

export const metadata: Metadata = {
  title: { absolute: "School ERP: attendance, exams, fees and payroll for Indian schools" },
  description: "One place for a school's daily work, in the school's own name and colours. Attendance, timetable, exams, fees, admissions, payroll, library, transport and hostel.",
  alternates: { canonical: "/" },
};

const day = [
  ["7:20 am", "The first bus stop", "Every route has its stops in order, the times, and as many seats as the bus has. Families see their child's stop and the driver's name and number.", BusStops],
  ["8:30 am", "The bell, and the register", "Everyone starts present, so a teacher marks only who isn't. It works on the phone in their pocket. Parents of an absent child are told in the app.", Register],
  ["9:10 am", "A teacher is away", "The office sees which lessons need someone. The app won't put one teacher in two rooms at once.", Cover],
  ["12:10 pm", "The fee counter", "Take cash, UPI, a cheque or a bank transfer, and print the receipt. Families can also pay online, straight into the school's own Razorpay account.", Invoice],
  ["2:10 pm", "Marks for the half-yearly", "Teachers enter marks for their own classes. Your grades and pass mark are applied, and report cards come out with your crest on them.", Marks],
  ["4:00 pm", "The principal's half hour", "Which classes are slipping, who is below 75%, what is still owed. Each report downloads for a spreadsheet.", Report],
] as const;

const people = [
  ["School Admin", "Everything in the school", "Any other school"],
  ["Principal", "Everything, with fee and pay reports", "Changing fees, pay or accounts"],
  ["Vice Principal", "Students, classes, timetable, exams", "Fees and payroll"],
  ["Teacher", "Registers, marks and leave for their own classes", "Other classes' records, fees, payroll"],
  ["Accountant", "Fees, payroll and the student list", "Registers and marks"],
  ["Parent", "Their own children", "Anyone else's child"],
  ["Student", "Their own attendance, results and timetable", "Other students"],
] as const;

const columns = [["GR No", "Admission no"], ["Student DOB", "Date of birth"], ["Std", "Class"], ["V - A", "5 A"]] as const;

const questions = [
  ["Is there an app to install?", "No. It opens in the browser on any phone or computer, and every screen is made to fit a phone."],
  ["Can we take attendance in every period?", "Yes. Each school chooses once a day or every period, and can change its mind later."],
  ["Does a student need an email address?", "No. Students can sign in with the school's code and their admission number. Parents and staff use an email address."],
  ["Where does the money go when a parent pays online?", "Into the school's own Razorpay account. It never passes through us. Razorpay charges the school its own fees."],
  ["Does payroll work out PF, ESI and tax?", "No. It takes off unpaid days from attendance and leave. You type in provident fund, ESI, professional tax and TDS yourself."],
  ["Does it send SMS or WhatsApp messages?", "Not today. News reaches people in the app, and announcements can go by email too."],
] as const;

const wrap = "mx-auto max-w-6xl px-5 sm:px-8";
const h2 = "max-w-[22ch] text-3xl font-semibold tracking-[-0.03em] sm:text-[2.5rem] sm:leading-[1.08]";

export default function Page() {
  return (
    <>
      <section className="bg-school-deep text-white transition-colors duration-300">
        <div className={cn(wrap, "grid gap-x-14 gap-y-6 pt-14 lg:gap-y-10 lg:grid-cols-[minmax(0,1fr)_minmax(0,37rem)] lg:pt-20")}>
          <h1 className="text-[clamp(2.5rem,5.6vw,4.25rem)] leading-[1.02] font-semibold tracking-[-0.035em] lg:col-span-2">Your school, under its own name</h1>
          <div className="lg:pb-16">
            <p className="max-w-[46ch] text-lg text-school-light">Attendance, timetable, exams, fees and payroll in one place, wearing your crest and your colour. Try it on this page.</p>
            <div className="mt-8"><TryIt /></div>
            <div className="on-dark mt-8 flex flex-wrap items-center gap-x-6 gap-y-2">
              <Link href="/apply" className="inline-flex h-12 items-center rounded-md bg-white px-6 font-medium text-school transition-colors hover:bg-school-wash">Apply for your school</Link>
              <Link href="/features" className="inline-flex min-h-11 items-center font-medium underline">Everything it does</Link>
            </div>
          </div>
          <div className="-mb-16 self-end max-lg:mt-6 lg:-mb-20 lg:[zoom:1.25]"><TryPreview /></div>
        </div>
      </section>

      <section className={cn(wrap, "pt-32 pb-20")}>
        <h2 className={h2}>One day at <SchoolName /></h2>
        <p className="mt-4 max-w-[60ch] text-lg text-ink-soft">Six moments from an ordinary Tuesday, with the screens people would use. The names and amounts are made up.</p>
        <ol className="mt-10 border-t">
          {day.map(([time, title, text, Sample]) => (
            <li key={time} className="grid gap-x-10 gap-y-3 border-b py-9 md:grid-cols-[7rem_minmax(0,1fr)_minmax(0,25rem)]">
              <p className="text-xl font-semibold tracking-[-0.02em] whitespace-nowrap text-school">{time}</p>
              <div>
                <h3 className="text-xl font-semibold tracking-[-0.02em]">{title}</h3>
                <p className="mt-2 max-w-[48ch] text-ink-soft">{text}</p>
              </div>
              <div className="max-md:mt-2"><Sample /></div>
            </li>
          ))}
        </ol>
      </section>

      <section className="bg-school-wash py-20">
        <div className={wrap}>
          <h2 className={h2}>Each person opens only their part</h2>
          <p className="mt-4 max-w-[60ch] text-lg text-ink-soft">A teacher, accountant or office assistant can also be put in charge of the library, transport or hostel.</p>
          <table className="mt-10 w-full text-left">
            <thead className="max-md:sr-only"><tr className="border-b border-rule-strong/50 text-sm text-ink-soft"><th scope="col" className="w-1/4 py-3 font-medium">Who</th><th scope="col" className="py-3 font-medium">Can open</th><th scope="col" className="w-1/3 py-3 font-medium">Cannot open or do</th></tr></thead>
            <tbody>
              {people.map(([who, sees, not]) => (
                <tr key={who} className="border-b border-rule-strong/30 max-md:grid max-md:py-4">
                  <th scope="row" className="py-4 pr-6 align-top font-semibold max-md:py-0">{who}</th><td className="py-4 pr-6 align-top max-md:py-1">{sees}</td><td className="py-4 align-top text-ink-soft max-md:py-0"><span className="md:hidden">Not: </span>{not}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>

      <section className={cn(wrap, "grid gap-x-16 gap-y-10 py-20 lg:grid-cols-2")}>
        <div>
          <h2 className={h2}>Bring the list you already have</h2>
          <p className="mt-4 max-w-[52ch] text-lg text-ink-soft">Save the students from your old software or spreadsheet as a CSV file. We match its columns and class names to ours, and you correct what we got wrong.</p>
          <p className="mt-4 max-w-[52ch] text-ink-soft">You see the result before anything is saved. If a row has a mistake, such as a missing date of birth or an admission number used twice, you get the row number and the reason. Your corrections are remembered for the next file.</p>
        </div>
        <table className="w-full self-start text-left">
          <caption className="sr-only">How columns in an old file match</caption>
          <thead><tr className="border-b text-sm text-ink-soft"><th scope="col" className="py-3 font-medium">In your file</th><th scope="col" className="py-3 font-medium">Here</th></tr></thead>
          <tbody>{columns.map(([theirs, ours]) => <tr key={theirs} className="border-b"><td className="py-4 text-lg">{theirs}</td><td className="py-4 text-lg font-semibold text-school">{ours}</td></tr>)}</tbody>
        </table>
      </section>

      <section className="border-t py-20">
        <div className={cn(wrap, "grid gap-x-16 gap-y-8 lg:grid-cols-[minmax(0,5fr)_minmax(0,7fr)]")}>
          <h2 className={h2}>Children&apos;s records, kept apart</h2>
          <div className="grid max-w-[60ch] gap-4 text-lg">
            <p>The database itself refuses to show one school&apos;s records to another, even if our own code has a mistake.</p>
            <p>Every change is written to a log with who made it, when, and what it said before. A principal can read that log at any time.</p>
            <p className="text-ink-soft"><Link href="/security" className="font-medium text-ink underline">How your school&apos;s records are protected</Link></p>
          </div>
        </div>
      </section>

      <section className="border-t py-20">
        <div className={cn(wrap, "grid gap-x-16 gap-y-8 lg:grid-cols-[minmax(0,5fr)_minmax(0,7fr)]")}>
          <h2 className={h2}>Questions schools ask</h2>
          <div className="border-t">
            {questions.map(([q, a]) => (
              <details key={q} className="group border-b">
                <summary className="flex min-h-14 cursor-pointer list-none items-center justify-between gap-6 py-3 text-lg font-medium [&::-webkit-details-marker]:hidden">{q}<span aria-hidden className="relative size-4 shrink-0 text-school before:absolute before:inset-x-0 before:top-[7px] before:h-0.5 before:bg-current after:absolute after:inset-y-0 after:left-[7px] after:w-0.5 after:bg-current group-open:after:hidden" /></summary>
                <p className="max-w-[60ch] pb-5 text-ink-soft">{a}</p>
              </details>
            ))}
          </div>
        </div>
      </section>

      <section className="bg-school-deep py-20 text-white transition-colors duration-300">
        <div className={cn(wrap, "on-dark")}>
          <h2 className="max-w-[20ch] text-3xl font-semibold tracking-[-0.03em] sm:text-5xl sm:leading-[1.05]">Set up <SchoolName /></h2>
          <p className="mt-5 max-w-[54ch] text-lg text-school-light">Tell us the school&apos;s name, its city and who to talk to. We check every application by hand. Once yours is approved, we email you a link to set up your account.</p>
          <Link href="/apply" className="mt-8 inline-flex h-12 items-center rounded-md bg-white px-6 font-medium text-school transition-colors hover:bg-school-wash">Apply for your school</Link>
        </div>
      </section>
    </>
  );
}
