# School ERP

A multi-school management platform. Each school gets its own private workspace for academics, attendance, exams, fees and daily operations. A central console manages all the schools.

> **Status: April 2026.** Phases 0 to 7 are built and tested on demo data. No school uses it yet. What is left before the first one is under [Production](#production), and the [roadmap](#roadmap) shows the rest.

## Contents

- [Screenshots](#screenshots)
- [Features](#features)
- [User roles](#user-roles)
- [Technology](#technology)
- [How it works](#how-it-works)
- [Security](#security)
- [Project structure](#project-structure)
- [Running it locally](#running-it-locally)
- [Tests](#tests)
- [Adding a feature](#adding-a-feature)
- [Production](#production)
- [Roadmap](#roadmap)

## Screenshots

These show the demo schools, with invented people and amounts.

![Home page of a school admin: attendance for the last three weeks, registers still to take, fees received and overdue, and news](docs/screenshots/home.png)

<table>
<tr>
<td width="50%" valign="top"><img src="docs/screenshots/attendance.png" alt="Monthly register for one class, with absences in red and late arrivals in yellow"><br><b>Attendance:</b> the monthly register</td>
<td width="50%" valign="top"><img src="docs/screenshots/timetable.png" alt="Weekly timetable for one class, coloured by subject"><br><b>Timetable:</b> one class, one week</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="docs/screenshots/results.png" alt="Exam results for one class with marks, percentages and grades"><br><b>Exams:</b> results, ready to print as report cards</td>
<td width="50%" valign="top"><img src="docs/screenshots/fees.png" alt="Fees for the year: collected, still to come, and each quarter"><br><b>Fees:</b> what was billed and collected</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="docs/screenshots/collections.png" alt="Payments received in one month, with a total for each payment method"><br><b>Collections:</b> a month to check against the bank</td>
<td width="50%" valign="top"><img src="docs/screenshots/branding.png" alt="Branding page with colours, menu styles and corner styles, for a school that chose maroon"><br><b>Branding:</b> another school, with its own colour and menu</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="docs/screenshots/admissions.png" alt="Applications for next year with the step each has reached, and free seats in each class"><br><b>Admissions:</b> applications and free seats</td>
<td width="50%" valign="top"><img src="docs/screenshots/payroll.png" alt="Payroll for one month with earnings, deductions and take-home pay for each person"><br><b>Payroll:</b> a month waiting for approval</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="docs/screenshots/library.png" alt="Library loans with borrower, book and due date, and overdue ones marked"><br><b>Library:</b> who has which book</td>
<td width="50%" valign="top"><img src="docs/screenshots/transport.png" alt="One bus route with its stops in order, and the students who get on at each"><br><b>Transport:</b> one route, stop by stop</td>
</tr>
</table>

On a phone:

<table>
<tr>
<td width="25%" valign="top"><img src="docs/screenshots/phone-parent.png" alt="Parent home page with attendance, latest result and fees to pay"><br>A parent’s home page</td>
<td width="25%" valign="top"><img src="docs/screenshots/phone-invoice.png" alt="Invoice with its parts and a button to pay online"><br>A fee to pay</td>
<td width="25%" valign="top"><img src="docs/screenshots/phone-payment.png" alt="Practice payment page"><br>The practice payment page</td>
<td width="25%" valign="top"><img src="docs/screenshots/phone-attendance.png" alt="Teacher marking attendance, one student absent and one late"><br>A teacher taking attendance</td>
</tr>
</table>

The public website takes on a visitor's own school name and colour as they type:

![Public home page showing Greenfield Public School's name and colour in a preview of the product](docs/screenshots/website.png)

Reports for a school's leaders:

![Exam report with each class's average as a bar, and how many students got each grade](docs/screenshots/reports.png)

Each school also gets its own sign-in page:

![Sign-in page in the colours of Greenfield Public School](docs/screenshots/sign-in.png)

## Features

| Area | What it covers |
|---|---|
| Academics | Years, classes, sections, subjects, enrolment with seat limits, year-end promotion |
| People | Students, guardians, teachers and staff, with CSV import that matches columns and class names from older software |
| Attendance | Students once a day or in every period, as each school chooses. Staff attendance, monthly registers, absences excused by approved leave, parents told about absences |
| Timetable | Weekly timetable, clash prevention, cover lessons when a teacher is away |
| Leave | Requests, approvals and notes |
| Exams | Papers and dates for each class, written and internal marks, each school's own grades and pass mark, remarks, PDF report cards with the school's logo |
| Fees | Amounts for each class, invoices sent to a whole year at once, extra charges for one student, concessions that a second person approves, payments, refunds, PDF receipts, monthly collections to check against the bank, overdue list and reminders |
| Payroll | A salary for each person, monthly payroll that takes off unpaid days from attendance and leave, approval by a second person, PDF payslips, a file for the bank or accountant. Provident fund, ESI, professional tax and TDS are typed in, not worked out |
| Admissions | An application form on the school's own page, or typed in by the office. Review, interview, waiting list and offer, free seats in each class, emails to the family, a page where they follow progress, and enrolment as a student in one step |
| Library | Catalogue with a number for each copy, a desk for lending and returning, renewals, lost and withdrawn copies, how long and how many as each school chooses, overdue list and reminders |
| Transport | Routes with stops and times, vehicle and driver, a seat for each student within the bus's limit, guardians' numbers for each stop. Families see their stop, times and driver |
| Hostel | Hostels for girls, boys or both, rooms and beds that can't be overfilled, moving in, out and between rooms, with past stays kept |
| Communication | Announcements to everyone, staff, families or one class; in-app notifications, optional email |
| School branding | Logo, any colour, motto, three menu styles, three corner styles, and a sign-in page of the school's own |
| Student sign-in | School code and admission number, for students without an email address |
| Reports | Attendance for any days by class, with students below a line you choose. Fees by class and by month. Exam results by class, subject and grade. Each downloads as a CSV file with a row for every student, or for every subject in the case of exams |
| Handing over | A School Admin passes their role on by email. If the admins have gone or are in dispute, a Super Admin can replace them all, with a reason kept in the school's audit log |
| Online payment | Through each school's own Razorpay account, so the money goes straight to the school |
| Public website | Home, features and safety pages, and an application form for schools |
| Platform console | School applications and approval, suspension, admin invitations and takeovers |

`PAYMENT_GATEWAY` decides how families pay online:

| Value | What happens |
|---|---|
| `mock` | The default in development. Parents see a practice page where they choose how the payment ends. The API refuses to start with it in production |
| `razorpay` | Each School Admin connects the school's own account under **School settings**. Until they do, families see no pay button |
| empty | No online payments. Cash, cheque, UPI and bank payments are recorded by the office, as always |

The Razorpay code is tested against a stand-in for its service, **not yet against a real account**. Try it with Razorpay's test keys on a staging server first.

## User roles

| Role | Access |
|---|---|
| Super Admin | Platform console |
| Plain User | An account with no school yet |
| School Admin | Whole school |
| Principal, Vice Principal | School operations |
| Teacher | Assigned sections and subjects |
| Accountant | Fees and payroll |
| Student | Own records |
| Parent | Linked children |
| Staff | Own records. A school can also let a teacher, accountant or staff member run the library, transport or hostel |

The full permission table is in the [architecture document](docs/ARCHITECTURE.md#6-permissions).

## Technology

| Part | Choice |
|---|---|
| Web | Next.js, TypeScript, Tailwind CSS, shadcn/ui, Phosphor icons |
| API and worker | Go, Huma |
| Database | PostgreSQL, pgx, sqlc, goose |
| Background jobs | River |
| Files and email | Cloudflare R2, Resend |
| Tests | `go test`, Playwright |
| Hosting | Docker, Caddy, managed PostgreSQL |

## How it works

```mermaid
flowchart LR
  U[Browser] --> C[Caddy]
  C -->|/api| A[Go API]
  C --> W[Next.js]
  W --> A
  A --> P[(PostgreSQL)]
  J[Go worker] --> P
  J --> E[Email]
```

- The web app never connects to the database. All rules and permission checks are in the API.
- The API and worker are one Go program started with different commands.
- Website types are generated from the API, so the two stay in step.

## Security

- **School isolation:** PostgreSQL row-level security blocks access to other schools' data, even if application code has a bug.
- **Permissions:** every API route must declare who can use it, or the API will not start.
- **Login:** Argon2id password hashing, revocable sessions, lockout after repeated failures.
- **Audit log:** database triggers record who changed what, with old and new values.
- **Payment keys:** a school's Razorpay secrets are encrypted before they are saved, and never shown again.
- **Payments:** counted only when Razorpay itself confirms them, never because a browser says so.
- **Secrets:** kept in environment variables and never committed.

## Project structure

```
api/            Go API, worker and database migrations
web/            Next.js website and dashboards
docs/           Architecture, design system and API description
compose.yaml    PostgreSQL for development
```

## Running it locally

You need Go 1.27, Node.js 24 or later, pnpm and Docker. No settings are needed for development.

```sh
docker compose up -d --wait     # PostgreSQL on port 5440
cd api
go run . migrate                # create the tables
go run . seed                   # add two demo schools
go run . serve                  # API on port 8080
```

In a second terminal, from the project folder:

```sh
cd web
pnpm install
pnpm dev                        # website on http://localhost:3000
```

Invitation, password reset, announcement and admission emails need the worker. In a third terminal, run `go run . work` in `api`. In development it prints emails instead of sending them.

### Demo accounts

The password for all of them is `DemoPassword` in [seed.go](api/internal/app/seed.go).

| Email | Who |
|---|---|
| `owner@demo.test` | Super Admin |
| `admin@demo.test` | School Admin, Greenfield |
| `teacher@demo.test` | Teacher, Greenfield |
| `parent@demo.test` | Parent with children in both schools |
| `admin2@demo.test` | School Admin, St. Mary's |

There is also `principal`, `vice`, `accounts`, `student` and `staff`, all at `@demo.test`.

Greenfield's own sign-in page is at http://localhost:3000/s/greenfield. Sign in as `admin@demo.test` and open **Branding** to change how the school looks. The design system is at http://localhost:3000/design.

The seed fills in attendance for the three weeks before the day you run it. Greenfield also has a published half-yearly exam and a final exam waiting for marks. Its admissions for 2026–27 are open at http://localhost:3000/s/greenfield/apply, and last month's payroll waits for `admin@demo.test` to approve it. It has a library, three bus routes and two hostels. `staff@demo.test` is the librarian.

## Tests

| Command | Folder | Checks |
|---|---|---|
| `go test ./...` | `api` | Isolation, permissions, login, invitations, seat limits, imports, attendance, leave, timetable clashes, announcements, marks and grades, report cards, promotion, fees, double and forged payments, admissions, payroll, library loans, bus seats, hostel beds, reports, handing over a school, Razorpay payments against a stand-in, school branding and jobs, on a temporary database |
| `pnpm e2e` | `web` | Main journeys in a real browser. Uses the seeded development database, and leaves a suspended test school, some test leave, a test application, a test library book and today's register behind |
| `pnpm lint` and `pnpm types` | `web` | Code style and types |

GitHub runs all of these on every push to `main` and every pull request.

## Adding a feature

1. Add a migration in `api/internal/db/migrations`. A school table needs `school_id`, row-level security, a `tenant` policy, grants for `app_school` and the `audit` trigger. Copy `academic_years`.
2. Write the SQL in the module's `queries.sql`, list that file in `sqlc.yaml`, then generate the Go code from `api`:
   ```sh
   docker run --rm -v "$PWD:/src" -w /src sqlc/sqlc:1.32.0 generate
   ```
3. Add its permissions to `api/internal/access/access.go`.
4. Declare routes with `httpapi.Route`, and add the module to `app.New`.
5. Update the website's types: `go run . openapi > ../docs/openapi.yaml` in `api`, then `pnpm api` in `web`.
6. Build the screen from [the design system](docs/DESIGN.md).

A test fails if a school table is missing its protection.

## Production

Settings are listed in [.env.example](.env.example). The API and worker refuse to start if one is missing. Keep a safe copy of `SECRETS_KEY`: without it, every school must enter its Razorpay keys again. Create the first Super Admin with `api create-admin <email> <name>`, which prints a one-time link to set the password.

Not done yet, and needed before the first real school:

- Docker images and the server setup
- Backups, and a practised restore
- Error tracking and uptime alerts
- An independent security review, and legal advice on children's data
- A real Razorpay payment from start to finish
- The product's name, prices, a contact address, a privacy policy and terms for the public website

## Roadmap

- [x] Architecture
- [x] **Phase 0:** foundation, school isolation, login, permissions, audit log, design system
- [x] **Phase 1:** schools, people, classes, CSV import
- [x] **Phase 2:** attendance, leave, timetable, announcements
- [x] **Phase 3:** exams, report cards, promotion
- [x] **Phase 4:** fees, receipts, mock online payments
- [x] **Phase 5:** admissions, payroll
- [ ] **Pilot:** first real school
- [x] **Phase 6:** library, transport, hostel
- [x] **Phase 7:** reports, public website, handing over a school, Razorpay payments
- [ ] **Phase 8:** school websites with their own domains, through a separate [website builder](docs/WEBSITE_BUILDER.md)

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for the full design and [docs/DESIGN.md](docs/DESIGN.md) for the interface.

## Licence

Private and proprietary. All rights reserved.
