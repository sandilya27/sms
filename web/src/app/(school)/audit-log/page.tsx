import type { Metadata } from "next";
import Link from "next/link";
import { LocalTime } from "@/components/local-time";
import { buttonVariants } from "@/components/ui/button";
import { Empty, PageHeader } from "@/components/ui/page";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import type { Schemas } from "@/lib/api";
import { rupees } from "@/lib/format";
import { roleNames } from "@/lib/roles";
import { read } from "@/lib/server";

export const metadata: Metadata = { title: "Audit log" };

type Entry = Schemas["AuditEntry"];

const events: Record<string, string> = {
  "login.succeeded": "Signed in",
  "login.failed": "Sign-in failed",
  "permission.denied": "Refused: no permission",
};
const verbs: Record<string, string> = { insert: "added", update: "changed", delete: "removed" };
const things: Record<string, string> = {
  academic_years: "Academic year", memberships: "Role", schools: "School", school_logos: "Logo",
  classes: "Class", subjects: "Subject", sections: "Section", students: "Student", guardians: "Guardian", student_guardians: "Guardian link",
  employees: "Staff record", enrollments: "Class place", teaching_assignments: "Teaching", invitations: "Invitation", import_matches: "Import matching",
  periods: "Period", timetable_slots: "Lesson", cover_lessons: "Cover", leave_requests: "Leave", attendance_registers: "Register",
  student_attendance: "Student attendance", staff_attendance: "Staff attendance", announcements: "Announcement", users: "Account",
  exams: "Exam", exam_subjects: "Paper", marks: "Marks", remarks: "Remark", report_cards: "Report card", grade_scales: "Grades",
  fee_structures: "Fee", fee_components: "Fee amount", invoices: "Invoice", invoice_lines: "Invoice line", waivers: "Concession", payments: "Payment", refunds: "Refund",
  payment_attempts: "Online payment", payment_events: "Gateway message", payment_accounts: "Razorpay account",
  admission_applications: "Application", admission_events: "Application step", salary_structures: "Salary", salary_components: "Salary amount",
  payroll_runs: "Payroll month", payslips: "Payslip", payslip_lines: "Payslip line",
  books: "Book", book_copies: "Book copy", loans: "Loan", routes: "Bus route", stops: "Bus stop", route_assignments: "Bus seat", hostels: "Hostel", rooms: "Hostel room", room_allocations: "Hostel bed",
};
const boring = new Set(["id", "created_at", "updated_at", "token_hash", "receipt"]);

function what(e: Entry) {
  if (!e.table) return events[e.action] ?? e.action;
  return `${things[e.table] ?? e.table} ${verbs[e.action.split(" ").pop()!] ?? ""}`;
}

function changes(e: Entry) {
  const before = e.old ?? {}, after = e.new ?? {};
  return Object.keys({ ...before, ...after })
    .filter((k) => !boring.has(k) && !/_(id|by)$/.test(k) && before[k] !== after[k])
    .map((k) => {
      const text = (v: unknown) => (k === "amount" ? rupees(Number(v)) : k === "role" ? roleNames([String(v)]) : String(v ?? "empty"));
      return { field: k.replaceAll("_", " "), from: e.old && text(before[k]), to: e.new && text(after[k]) };
    });
}

export default async function Page({ searchParams }: PageProps<"/audit-log">) {
  const before = Number((await searchParams).before) || 0;
  const entries = await read<Entry[]>(`/audit-logs?before=${before}`);
  return (
    <>
      <PageHeader title="Audit log">Every change in this school, newest first. Nobody can edit or delete these entries.</PageHeader>
      {entries.length === 0 ? (
        <Empty title={before ? "No older entries" : "Nothing recorded yet"}>Changes appear here as soon as they are saved.</Empty>
      ) : (
        <Table label="Audit log">
          <TableHeader>
            <tr><TableHead>When</TableHead><TableHead>Who</TableHead><TableHead>What</TableHead><TableHead>Details</TableHead></tr>
          </TableHeader>
          <TableBody>
            {entries.map((e) => (
              <TableRow key={e.id}>
                <TableCell className="whitespace-nowrap"><LocalTime value={e.at} /></TableCell>
                <TableCell className="whitespace-nowrap">{e.user ?? "System"}</TableCell>
                <TableCell className="font-medium whitespace-nowrap">{what(e)}</TableCell>
                <TableCell>
                  <ul className="flex flex-wrap gap-x-5 gap-y-1">
                    {changes(e).map((c) => (
                      <li key={c.field}>
                        <span className="text-ink-soft">{c.field}</span>{" "}
                        {c.from && <del className={c.to ? "text-ink-soft" : undefined}>{c.from}</del>} {c.to && <ins className="no-underline">{c.to}</ins>}
                      </li>
                    ))}
                  </ul>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
      {entries.length === 50 && (
        <Link href={`/audit-log?before=${entries[49].id}`} className={buttonVariants({ variant: "outline", className: "mt-6" })}>Older entries</Link>
      )}
    </>
  );
}
