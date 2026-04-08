import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Safety",
  description: "How School ERP keeps each school's records apart, controls who sees what, and records every change.",
  alternates: { canonical: "/security" },
};

const parts = [
  ["Each school is walled off", ["Every record belongs to one school. The database checks this on each read and each change, so a mistake in our own code cannot show your students to another school.", "Automated tests try to cross that wall every time we change the product."]],
  ["People see their own part", ["Access follows the role you give someone, and for teachers and parents it stops at their own classes and children. The server checks it, not just the screen, so guessing a web address opens nothing.", "A person who works at two schools has separate access in each."]],
  ["Passwords", ["We store a scrambled form that cannot be turned back into the password, not the password itself. Repeated wrong guesses lock the account for a while. A sign-in lasts at most seven days, and changing a password ends the others."]],
  ["Every change is on record", ["Who, when, the old value and the new one. The database writes the log by itself, and nobody at the school can edit it. School Admins and Principals can read it.", "Downloads of attendance, results, fee and pay files are recorded too."]],
  ["Money needs two people", ["One person records a fee concession and another approves it. Payroll works the same way. Payments, receipts and refunds are never deleted, only corrected by a new entry."]],
  ["Online payments", ["Card and bank details are typed on Razorpay's page and never reach us. A payment counts only once Razorpay itself confirms it to our server.", "The keys to your Razorpay account are stored encrypted, and are never shown again, even to you."]],
  ["When the person in charge leaves", ["A School Admin can hand the role to someone new by email. If the admin has gone or there is a dispute, we can invite a replacement. The reason is kept in the school's log, and the school can see the invitation before it is accepted."]],
] as const;

export default function Page() {
  return (
    <div className="mx-auto max-w-6xl px-5 py-14 sm:px-8 lg:py-20">
      <h1 className="max-w-[18ch] text-[clamp(2.25rem,5vw,3.5rem)] leading-[1.05] font-semibold tracking-[-0.035em]">How your school&apos;s records are protected</h1>
      <p className="mt-4 max-w-[56ch] text-lg text-ink-soft">Written for a principal or trustee, not an engineer. It describes what the product does today.</p>
      <div className="mt-12 border-t">
        {parts.map(([title, text]) => (
          <section key={title} className="grid gap-x-16 gap-y-3 border-b py-9 lg:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]">
            <h2 className="text-xl font-semibold tracking-[-0.02em]">{title}</h2>
            <div className="grid max-w-[65ch] gap-3 text-ink-soft">{text.map((p) => <p key={p}>{p}</p>)}</div>
          </section>
        ))}
      </div>
    </div>
  );
}
