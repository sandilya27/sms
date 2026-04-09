# School ERP: Architecture

Status: April 2026. Phases 0 to 7 are built and tested, Razorpay only against a stand-in for its service. Later phases are plans.

## 1. Decisions

| Area | Choice | Why |
|---|---|---|
| Country | India: INR, `Asia/Kolkata`, +91 phones, PIN codes, April to March school year by default | First market |
| Product | Multi-school SaaS, sold to schools | Isolation and money handling come before feature count |
| Frontend | Next.js (App Router), TypeScript, Tailwind, shadcn/ui | Public website and dashboards in one app |
| Backend | Go: standard `net/http` with Huma | Fast, low memory, ships as one small program. Huma validates input and produces the API description |
| Database | PostgreSQL only, via pgx and sqlc; goose for migrations | Plain SQL checked at build time, transactions, row-level security |
| Login | Our own: database sessions, Argon2id | Suspending a user or school takes effect on the next request |
| Web/API types | TypeScript types generated from the API description | Web and API cannot drift apart unnoticed |
| Jobs | River, separate worker process | Runs on Postgres, so no Redis |
| Payments | Razorpay payment links, into each school's own account. A mock gateway for practice. Cash, cheque, UPI and bank transfer recorded by the office | The money never passes through us, and card details never reach our pages |
| Files / email | Cloudflare R2 / Resend | |
| PDF | `go-pdf/fpdf`, with `go-text/typesetting` for Indian scripts and Noto Sans fonts built in | Handles school logos and names in English and nine Indian scripts, with no browser on the server |
| School websites | A separate website builder project, used through its API | It can serve other products too. Design: [WEBSITE_BUILDER.md](WEBSITE_BUILDER.md) |
| Tests | `go test` against real Postgres, Playwright for key journeys | |
| Repo | One repository: `api/` (Go) and `web/` (pnpm) | |

## 2. System overview

```mermaid
flowchart LR
  B[Browser] --> C[Caddy: HTTPS, one domain]
  M[Mobile app, later] --> C
  C -->|"/api/*"| A[Go API]
  C -->|everything else| W[Next.js]
  W -->|server-side reads, forwards cookie| A
  A --> P[(PostgreSQL)]
  J[Worker] --> P
  A --> R[R2 private files]
  J --> R
  J --> E[Resend email]
```

Rules:

- Only the API and worker touch the database. Next.js never does.
- Web and API share one domain, so there is no CORS and login cookies stay simple.
- API, worker and migrations are one Go program and Docker image, started with different commands.
- All API routes start with `/api/v1`, so a mobile app can depend on them later.

## 3. Repository layout

```
api/
  main.go                   commands: serve, work, migrate
  internal/
    httpapi/route.go        the one way to declare a route (section 6)
    access/                 who is signed in, and the permission map
    auth/                   login, passwords, resets
    db/                     migrations, sqlc output, WithTenant()
    <module>/               students, fees, exams, ...
      routes.go             HTTP: input, permission, response
      service.go            rules
      queries.sql           SQL, compiled by sqlc
      service_test.go
web/src/
  app/(marketing)/          public site, school application form
  app/(auth)/               login, invite, password reset
  app/(school)/             all school roles; menu built from permissions
  app/(platform)/admin/     Super Admin console
  components/ui/            the design system (docs/DESIGN.md)
  lib/server.ts             reads, in server components
  lib/api.ts                changes, from the browser
  lib/api-types.ts          generated, never edited by hand
docs/
```

There is no repository layer: services call the sqlc queries directly. A module calls another module's service and never writes to its tables.

Frontend data: server components read from the API. Forms submit with `lib/api.ts`, then refresh the page data. The register and the timetable editor are client-side; the gradebook will be too.

## 4. Keeping schools apart

This is the most important part of the product. There are four layers:

1. **Session:** the active school comes from the login session, never from the URL or request body. Membership and school status are checked on every request.
2. **Transaction:** every school request runs inside `WithTenant()`, which sets the school for that transaction only.
3. **Row-level security:** Postgres hides and refuses rows from other schools, even if a query forgets its filter.
4. **Foreign keys:** links between school tables include `school_id`. Postgres foreign-key checks bypass row-level security, so without this a row could point into another school.

```sql
-- WithTenant() runs these first in every transaction
select set_config('app.school_id',  $1, true),
       set_config('app.user_id',    $2, true),
       set_config('app.request_id', $3, true),
       set_config('app.action',     $4, true);

-- on every school-owned table
alter table students enable row level security;
create policy tenant on students to app_school
  using      (school_id = nullif(current_setting('app.school_id', true), '')::uuid)
  with check (school_id = nullif(current_setting('app.school_id', true), '')::uuid);
create policy platform on students for select to app_platform using (true);

-- links always carry the school
alter table students add unique (school_id, id);
alter table enrollments add foreign key (school_id, student_id)
  references students (school_id, id);
```

With no school set, a query returns no rows.

Database roles:

| Role | Used by | Access |
|---|---|---|
| `app_owner` | Migrations and setup commands | Owns tables. Owners skip row-level security, so the API and worker never connect as this role |
| `app` | API and worker login | Accounts and sessions only. It cannot read school data until a transaction switches to a role below |
| `app_school` | School routes and jobs | One school at a time |
| `app_platform` | Super Admin routes | Reads across schools |

Forgetting to choose a school gives an error, not data. This needs PostgreSQL 16 or later.

`memberships` also lets users read their own rows, so login can list their schools before one is selected.

Every job payload includes `schoolId`, and the job runs through `WithTenant()`. File keys start with `schools/<school_id>/`; downloads use short-lived links issued after a permission check.

**Required test:** list every table with a `school_id` column. Fail if one lacks row-level security, or if school A can read or write school B's rows.

## 5. Login and accounts

- One `user` account per person. `memberships` links it to schools and roles, so a parent can have children in two schools.
- Students and staff can exist without a login; `user_id` is optional on their profiles.
- Accounts are created by invitation. Self-registration only submits a school application.
- Only two database functions can add a role. `accept_invitation()` needs the emailed token. `set_student_password()` gives only the student role, only in the current school, and refuses an account that has an email address. No database role the API uses can add a role directly.
- Students without an email sign in with the school code, admission number and a password. The school prints the first password, which is shown once and must be replaced before anything else works. A forgotten one is replaced by the school.
- Changing someone's email withdraws invitations sent to the old one. Marking an employee or student as left ends their access to the school at once. A school always keeps at least one School Admin.
- Database sessions in an `HttpOnly`, `Secure`, `SameSite=Lax` cookie. State-changing requests also check `Origin`.
- Session, invitation and reset tokens are random. Only their hashes are stored; invitations and resets expire and work once.
- Changing a password ends all other sessions.
- Login and reset give the same answer whether or not the account exists.
- Accounts lock temporarily after repeated failures, with IP rate limits on login and reset.
- Two-factor login for Super Admin, School Admin and Accountant before the first paying school.
- **Handing over a school.** A School Admin invites someone to take over. Accepting gives that person the role and ends the giver's, in one step. It stops working if the giver is no longer an admin.
- **Takeover.** A Super Admin can invite one person to replace every School Admin, giving a reason. Accepting ends the others' role and withdraws every other admin invitation, so nobody who was replaced can come back through one. The school sees the invitation but can't withdraw it. The reason is kept on the invitation, and so in the school's audit log.
- We write this code ourselves, so it needs its own tests and a security review before the pilot.
- A mobile app can use the same sessions as bearer tokens.

## 6. Permissions

A permission is `resource:action` with a scope:

| Scope | Meaning |
|---|---|
| `own` | Own records, or linked children for parents |
| `class` | Sections or subjects assigned to the teacher |
| `school` | Whole school |

The role map lives in the API. The web app receives the current user's permissions at login to build menus and hide buttons; **the API makes the actual decision**. The API refuses to start if a route has no permission. If someone has several roles, the widest scope wins:

```go
httpapi.Route(api, httpapi.Op{
    Method:     "GET",
    Path:       "/registers",
    Permission: "attendance:manage", // public routes must say so explicitly
}, listRegisters)
```

`Route` handles session, permission, validation, the school transaction and errors in one place. The scope passed to the handler tells the service which rows to allow.

Starting role map (S = school, C = class, O = own, r = read, w = create/update, a = approve):

| Area | School Admin | Principal | Vice Principal | Teacher | Accountant | Student | Parent | Staff |
|---|---|---|---|---|---|---|---|---|
| Settings, roles | S rw | S r | S r | | | | | |
| Classes, subjects, years | S rw | S rw | S rw | C r | S r | O r | O r | |
| Students, parents | S rw | S rw | S rw | C r | S r | O r | O r | |
| Teachers, staff | S rw | S rw | S r | O r | S r | | | O r |
| Student attendance | S rw | S rw | S rw | C rw | | O r | O r | |
| Staff attendance | S rw | S rw | S rw | O r | S r | | | O r |
| Exams, marks, remarks | S rw | S rw | S rw | C rw | | O r | O r | |
| Timetable, cover | S rw | S rw | S rw | S r | | O r | O r | |
| Leave | S rwa | S rwa | S rwa | O rw, C a | O rw | O rw | O rw | O rw |
| Fees | S rwa | S r | | | S rw | O r | O r, pay | |
| Payroll | S rwa | S r | O r | O r | S rw | | | O r |
| Admissions | S rwa | S rwa | S rw | | S r | | | |
| Library, transport, hostel | S rw | S rw | S rw | O r | S r | O r | O r | O r; S rw if assigned |
| Announcements | S rw | S rw | S rw | O r | O r | O r | O r | O r |
| Audit log | S r | S r | | | | | | |

Super Admin and Plain User are platform-level and get no school access by default. "If assigned" is a duty on the membership (library, transport or hostel), which a School Admin gives to a teacher, accountant or staff member under **Accounts**. It opens that area for the whole school and nothing else. An Accountant sees all three areas. Everyone may read the library's catalogue, but only the people who run the library see who has a book. Nobody can approve their own leave or waiver, a payroll they sent, or their own child's leave. Nobody can change their own pay.

A teacher may take the register for any section they teach, and for a lesson they cover on that date. Only the class teacher decides a student's leave; without one, it goes to the school's leaders.

Marks are entered by the section's class teacher, the subject's teacher there, or a leader. Only the class teacher or a leader writes remarks. Leaders set up exams, publish them and move students to the next year. Families see a result only once it is published.

In admissions, a Vice Principal can review, interview and use the waiting list. Only a School Admin or Principal offers a place or turns a child down.

## 7. Database

Every school table has `id` (uuid), `school_id`, `created_at` and `updated_at`. Students and employees are never deleted; they get a `left_on` date. Classes, subjects and sections can be deleted while nothing uses them. Financial and audit records are never deleted.

| Module | Tables |
|---|---|
| Platform | `schools`, `school_logos`, `school_applications`, `platform_settings`, `feature_flags`, `email_templates` |
| Identity | `users`, `sessions`, `auth_tokens`, `auth_throttle`, `memberships`, `invitations` |
| Academics | `academic_years`, `classes`, `sections`, `subjects`, `class_subjects`, `teaching_assignments` |
| People | `students`, `guardians`, `student_guardians`, `employees` (teachers and staff), `enrollments` |
| Attendance | `attendance_registers`, `student_attendance`, `staff_attendance` |
| Leave | `leave_requests` |
| Timetable | `periods`, `timetable_slots`, `cover_lessons` |
| Exams | `grade_scales`, `exams`, `exam_subjects`, `marks`, `remarks`, `report_cards` |
| Fees | `fee_structures`, `fee_components`, `invoices`, `invoice_lines`, `waivers`, `payment_attempts`, `payments`, `refunds`, `payment_events`, `payment_accounts` |
| Payroll | `salary_structures`, `salary_components`, `payroll_runs`, `payslips`, `payslip_lines` |
| Admissions | `admission_applications`, `admission_events` |
| Library | `books`, `book_copies`, `loans` |
| Transport | `routes`, `stops`, `route_assignments` |
| Hostel | `hostels`, `rooms`, `room_allocations` |
| Communication | `announcements`, `notifications` |
| System | `counters`, `files`, `audit_logs`, `idempotency_keys` |

Rules the database enforces:

| Rule | How |
|---|---|
| One attendance mark per student per day, or per period | Unique `(school_id, student_id, date, period_id)`, where a missing period counts as a value |
| No teacher or section clash | Unique on year, day, period and teacher; same for section. Periods can't overlap (exclusion constraint) |
| No overlapping leave for one person | Exclusion constraint on the date range |
| A book copy is loaned once at a time | Unique on `copy_id` where `returned_at is null` |
| One active bed or bus seat per student | Partial unique index on active rows |
| Section, bus or room never overfilled | Lock the parent row, count, insert, all in one transaction |
| Receipt, invoice and application numbers never repeat | Update the `counters` row in the same transaction |
| Same gateway event never processed twice | Unique `(provider, event_id)` |

Clash prevention assumes one set of non-overlapping periods per school. Schools with several bell schedules will need a time-range check.

Each school chooses in its settings to take student attendance once a day (the default) or in every period. Both are stored the same way, so a school can switch at any time and keep its history. Percentages are worked out per day: missing 2 of 8 periods counts as 0.75 of a day.

Each school's look (colour, menu, corners, motto) is in `schools`, and its logo in `school_logos`. A logo is a PNG of at most 512 pixels a side. It sits in Postgres until R2 is set up, and is served at `/logos/<hash>`; a new logo has a new address, so browsers can keep it for good. Logos and looks are public, because the sign-in page shows them. A school's name and look can be read by anyone who knows its code.

Approved leave is not copied into attendance. An absence shows as excused when approved leave covers that date, so the two cannot disagree.

Report cards and payslips store a snapshot when published. Later mark or salary edits do not change them.

Exams work like this:

- A paper is one subject for one class in one exam. It has written marks and, if the school wants, internal marks (CBSE's 80 + 20).
- An exam can be published only when every student has a mark or is marked absent in every paper. Publishing makes one report card per student, closes the marks and notifies families. To correct a mark, a leader reopens the exam, which withdraws the cards, and publishes again.
- Percentages are rounded to one decimal place before a grade is chosen. Schools start with the CBSE bands and a 33% pass mark, and can change both.
- Report card PDFs are drawn from the snapshot when someone opens them, so no file is stored. A class of 60 takes under a tenth of a second.
- Indian scripts are drawn as shapes in the PDF, so that text prints correctly but can't be searched or copied. Urdu isn't supported yet.
- Each exam has its own report card. Terms are not combined or weighted, and there are no ranks.

Promotion needs no table of its own: it adds next year's `enrollments` row and leaves this year's alone. Students can be placed a few at a time. Marking someone as leaving sets `left_on` to today and ends their access.

## 8. Fees and payments

- Money is stored as whole paise. The currency is INR, shown with Indian grouping (₹1,25,000).
- Balance = invoice lines - waivers - payments + refunds. It is calculated, never edited.
- Mistakes are corrected with a refund or void entry that needs a reason.

```mermaid
sequenceDiagram
  Parent->>API: Pay invoice
  API->>API: Create payment_attempt (server sets amount)
  API->>Gateway: Ask for a payment page (after saving)
  API-->>Parent: Its address
  Parent->>Gateway: Pay
  Gateway->>API: Signed webhook
  API->>API: Check signature, amount and duplicate event
  API->>API: Save payment + receipt number (one transaction)
  API->>Worker: Create PDF, notify parent
```

How it works:

- A fee belongs to a year and holds the amounts each class pays. Sending it makes one invoice per student and closes the amounts. Students who join later are counted as waiting, and get theirs when it is sent again.
- A fee can be withdrawn, which voids its invoices, only while nobody has paid. A single invoice can be voided once its money has been refunded.
- The `invoice_balances` view is the only place a balance is worked out. Anything that changes a balance locks the invoice first, so two payments at once can't both fit.
- The app's database role may add payments, refunds and invoice lines but never change or delete them.
- Every payment and refund form carries a request id, so sending it twice saves it once.
- A recorded payment can't be more than the balance. An online one is always saved, because the money has already moved: if the invoice was paid or voided meanwhile, it shows as overpaid until someone refunds it.
- A concession (a row in `waivers`) counts only once a School Admin approves it, never one they asked for or one for their own child. A school with a single admin therefore needs an accountant to ask.
- A receipt is a copy made with the payment, so later changes to the school's name or the invoice never reach it. A refund is added to it as a note.
- **Collections** lists every payment and refund on the day the money moved, with totals for each method and a file for a spreadsheet. Its net total equals payments less refunds on the invoices.

### Online payments

`PAYMENT_GATEWAY` picks `razorpay`, `mock` or none. Both gateways are one Go type with `Name`, `CreateCheckout` and `ParseWebhook`, and both save payments through the same `record` function.

- **Each school connects its own Razorpay account** under School settings (`payment_accounts`). The API checks the keys with Razorpay before saving them. Both secrets are encrypted with `SECRETS_KEY` and tied to the school, so a row copied to another school can't be opened. They are never returned, and the audit log leaves them out. Production refuses test keys.
- **The attempt is saved before Razorpay is asked for a page,** and no transaction is open during that call. A slow Razorpay therefore never blocks the invoice, and money can't arrive for an attempt we don't know.
- **A page lasts 30 minutes and is offered again** while it has five left, so two tabs can't pay one bill twice. Only the fee's title and amount are sent, nothing about the child.
- **Coming back to our page proves nothing.** It says the payment is being confirmed, and refreshes until the webhook has been recorded.
- **Webhooks** go to an address that names the school, and are checked with that school's secret. Messages about anything else in the school's Razorpay account are accepted and ignored, because Razorpay switches off a webhook that keeps failing.
- **Nothing depends on the webhook alone.** Every 10 minutes the worker asks Razorpay about payments with no result yet, for up to 7 days. A mistyped webhook secret delays a payment but doesn't lose it.
- **Turning online payment off** hides the button. Payments already begun still count.
- **Refunds** are made in the school's Razorpay dashboard and then recorded here.

**Safety rule:** the API refuses to start in production with the mock gateway.

## 9. Admissions and payroll

Admissions:

- A school opens admissions for one year. Its page `/s/<code>/apply` then takes applications without an account. They are limited by address, and the family must agree to the school keeping the details.
- A family follows progress with the application number and their mobile number. They see the step and messages meant for them, never the school's own notes.
- Steps are new, in review, interview, waiting list, offered, enrolled, turned down and withdrawn. Each one adds an `admission_events` row, and emails the family if they gave an address.
- Free seats are the seats in a class's sections, less its students and open offers.
- Enrolling makes the student, guardian and enrolment in one transaction, with the same code and checks as adding a student by hand.
- Documents and application fees are not collected online. Documents need file storage first.

Payroll:

- A salary is a list of earnings and deductions with the first month it applies to. A change is a new salary, so earlier months keep the old one.
- `payroll_due(month)` counts unpaid days: before joining, after leaving, and absences or half days without approved leave. The accountant can type a different number.
- Earnings shrink with unpaid days, to the nearest rupee. Deductions stay as typed.
- Provident fund, ESI, professional tax and TDS are typed as deductions. The app does not work them out.
- A month goes from draft to waiting to approved to paid. The person who sent it cannot approve it, so a school needs a School Admin and one more person.
- Approval saves a copy on every payslip and tells the staff. After that, triggers stop any change to the month.
- Marking a month paid records the date. It moves no money. The app stores no bank details or PAN.

## 10. Library, transport and hostel

Library:

- A book is a title. Each copy has its own number, typed from the book or given by the app (`LIB-00042`), and is in use, lost or withdrawn.
- Lending and returning go by the copy's number, so a barcode scanner that types works too. The school sets how many days a loan lasts and how many books a student may have. Staff have no limit.
- Renewing counts from today and never shortens a loan. Marking a lent copy as lost ends the loan and records the loss.
- There are no fines. Charge for a lost or late book as an extra invoice in Fees.

Transport and hostel:

- A student has at most one seat and one bed. Giving a new one ends the old one in the same transaction, and the old row stays as history.
- Seats and beds are counted while the route or hostel row is locked, so the last one can't be given twice. They can't be cut below what is in use.
- A stop in use can't be removed. A route, hostel or room can be removed only when nobody uses it, and its history goes with it. The audit log keeps a record.
- A boy can't be placed in a girls' hostel, nor a girl in a boys' one.
- When `left_on` is set, a trigger ends the student's seat and bed. Library books stay on loan until they come back.
- Bus and hostel fees are ordinary fees or extra invoices. Placing a student does not charge anyone.

## 11. Audit log and reports

Reports add up other modules' records when opened. Nothing is stored for them.

- **Attendance** (`attendance:report`: School Admin, Principal, Vice Principal). A day counts once however many periods it had, so missing two of eight periods is a quarter of a day. Late counts as attended. Up to a year at a time.
- **Fees** (`fees:report`: School Admin, Principal, Accountant). A year holds its own fees, and other charges sent while it ran. The monthly part follows the day the money moved, so it matches Collections and not the year's bill.
- **Exams** (`exams:report`: as attendance). Read from published report cards, so it always agrees with what families received.

Every download is recorded in the audit log.

### Audit log

A Postgres trigger on every important table saves the old row, new row, user, school, action, request ID and time. Developers cannot forget it because it isn't in application code.

- The API's own database roles can read the log, but not change or delete entries.
- Password hashes and encrypted fields appear only as "changed".
- Logins, exports and permission failures are logged by the API, since no row changes.
- Platform events are in the same table with no school, so schools never see them.

## 12. Security and privacy

- Schools' Razorpay secrets are encrypted (AES-256-GCM) by the API. The key is kept outside the database. National ID, medical notes and bank details are not collected. If they ever are, encrypt them the same way.
- Files are private, with type and size checked on upload.
- Rate limits, security headers and validation on every input.
- Logs carry a request ID and never include personal data.
- CSV exports neutralise cells beginning with `=`, `+`, `-` or `@`, and are audited.
- The product holds children's data. Get legal advice on privacy law, consent and retention in India, starting with the Digital Personal Data Protection Act, before the pilot.

## 13. Background jobs

| Job | Trigger |
|---|---|
| Emails and announcement fan-out | On event |
| Receipt and payslip PDFs, if drawing them on request is too slow | On publish or payment |
| Online payments with no result yet | Every 10 minutes, with Razorpay switched on |
| Monthly payroll draft | Accountant starts it; safe to run again |
| Overdue books and fees | Daily. Families hear about each unpaid invoice once a month, and borrowers once for each due date |

CSV imports of up to 2,000 people run inside the request, and save everyone or nobody. Files from other software are matched first:

1. The API suggests a field for each column, and a section for each class name such as `V-A`. The user corrects them.
2. The choices are saved per school in `import_matches`, so the next file needs no matching. They are saved even when a row has a mistake.
3. A family phone fills in for a father or mother who has none. A parent with no phone is never merged with another person of the same name.

An announcement email becomes one job per reader, so a failure is retried for that reader only.

Jobs are queued in the same transaction as the change that caused them. Jobs may run twice, so each one must be safe to repeat.

## 14. Hosting

| Environment | Setup |
|---|---|
| Local | Postgres in Docker; API and worker with `go run`; web with `pnpm dev`; email printed to console |
| Staging | Same as production, with fake data and mock payments |
| Production | One VPS running Caddy, web, API and worker in Docker, plus **managed Postgres** with point-in-time recovery |

- Managed Postgres is worth paying for: losing a school's records would end the business.
- CI runs lint, tests and build for both parts, and fails if generated code is out of date. Migrations run before the new version starts and must work with the old version too.
- Practise a restore before the first real school, then quarterly.
- Add error tracking and uptime alerts before launch.

One VPS is a single point of failure. Web, API and worker keep no local state, so a second server can be added later.

## 15. Needed to sell it

The first three belong in the first release:

1. **CSV import** of students, guardians and staff.
2. **Year-end promotion** to the next class, including repeaters and leavers.
3. **Plan and expiry date per school**, managed by Super Admin. You can invoice schools manually at first.
4. Automated subscription billing, later.
5. SMS or WhatsApp messages, later. Many parents may not read email.

## 16. Build order

| Phase | Contents | Done when |
|---|---|---|
| 0. Foundation | Repo, database roles, isolation, login, `Route`, audit trigger, CI | The section 4 isolation test passes |
| 1. Schools and people | School approval, invitations, settings, years, classes, students, staff, parents, CSV import | A new school can be fully set up |
| 2. Daily use | Attendance, leave, timetable, announcements | Teachers can use it every day |
| 3. Exams | Exams, marks, remarks, report card PDFs, promotion | A term can be closed |
| 4. Fees | Structures, invoices, manual and mock payments, receipts, defaulters | An accountant can reconcile a month |
| 5. Office | Admissions, payroll | An applicant becomes a student, and staff get their payslips |
| **Pilot** | Simple website, monitoring, restore test, security review | **One real school uses it** |
| 6. Facilities | Library, transport, hostel | A librarian, transport manager and warden can each do their work, and families see theirs |
| 7. Growth | Advanced reports, full marketing site, ownership transfer, Razorpay | A leader can answer "how are we doing" without a spreadsheet, a school can change hands, and a family can pay online |
| 8. School websites | Connect the website builder: a site per school, its look copied from Branding, chosen notices as news, enquiries into admissions, sign-in link, own domain | A school publishes its own site from the ERP |

Each phase includes its own dashboards, permissions and tests.

Phase 8 needs stage B2 of the website builder, and Phase 5 for enquiries. The builder is a separate project, so it can be built alongside the other phases. The ERP keeps only a link to the school's site; pages, media and domains live in the builder. Nothing about a student is sent to it automatically.

## 17. Open decisions

| Question | Needed by | Default |
|---|---|---|
| Product name | Phase 0 | `sms` as a placeholder |
| Holiday calendar, leave balances and half-day leave? | Pilot | Not included. Ask the first schools |
