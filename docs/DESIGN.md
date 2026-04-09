# Design system

February 2026. The tokens are in [globals.css](../web/src/app/globals.css) and the components in [components/ui](../web/src/components/ui). Run the website and open `/design` to see every piece.

## The idea: every school's own letterhead

Every school already has a crest, a colour and a motto. They are on the gate, the diary and every letter home. So the app carries them too.

- **It looks like the school's own software.** The crest, name and motto lead the menu and the sign-in page. The school's colour is on the menu, the main buttons and the day's headline panel.
- **One colour does all the work.** A school picks one. Every other shade, the greys included, is worked out from it.
- **The work stays calm.** White panels on a faintly tinted page, one typeface, and colour only where it means something.

## What a school can change

An admin does this under **Branding**, with a live preview. The API stores it in `schools`, and `lookOf()` in [look.ts](../web/src/lib/look.ts) puts it on the page.

| Choice | Options |
|---|---|
| Logo | Any picture the browser can open. The browser turns it into a PNG of at most 512 pixels. Without one, we draw the school's initials on a shield |
| Colour | Eight ready ones, or any colour of its own |
| Menu | Light, school colour or dark |
| Corners | Square, soft or round |
| Motto | Up to 80 characters |

Each school also has its own sign-in page at `/s/<school code>`, dressed the same way. Invitations are too.

Schools can't change type, spacing, layout or status colours. That keeps every school readable, and keeps help pages and training true for all of them.

## What the research said

We found little formal research on school software. The evidence is mostly user reviews, vendor guides and design practice, so treat these as sensible starting points to test with real schools.

| Finding | What we do |
|---|---|
| Teachers complain about [too many icons, buttons and windows](https://berkeleyhighjacket.com/2022/features/switch-to-infinite-campus-proves-difficult) | A short menu in named groups, words beside every icon, one main button per view |
| Attendance is faster when [everyone starts present](https://www.albert.io/blog/attendance-quick-take/) and only exceptions are marked | Present is a quiet letter; absent, late and excused are filled in |
| Tables are easier to compare with [right-aligned numbers](https://eui.elastic.co/docs/components/tables/layout-guidelines/) and [equal-width digits](https://data.europa.eu/apps/data-visualisation-guide/table-design-scannability) | `numeric` columns, and equal-width digits everywhere |
| Generated interfaces look alike because they [keep the same default font, components and icons](https://geekyants.com/blog/why-everything-your-ai-builds-looks-the-same) | Our own type, colour and shape, applied over shadcn/ui |

## Rules

**Colour**
1. A school's colour may be anything, so its lightness is capped before use. White text on it has at least 8:1 contrast, and the text shades made from it at least 5.8:1 on their backgrounds. We measured 24 hues at 5 lightnesses in all three menus.
2. Use the tokens: `school` for buttons and selected things, `school-deep` for large areas, `school-wash` for quiet ones, `school-light` for text on `school-deep`. Never write a colour in a page. The only exceptions are the timetable's subject tints.
3. Status colours are the same in every school, and always come with a word or a letter. A button that removes something has a red outline, so it differs from the main button in a maroon school too.

**Type**
- [Geist](https://github.com/vercel/geist-font) for everything, Geist Mono for codes and passwords. Fixed sizes, and equal-width digits everywhere.
- Geist has no Indian scripts. When we translate the app, pair it with a Noto Sans family for each script.
- Body text stops at 65 characters a line.

**Layout**
- Related things share a `Panel`: white, with a 1px border and no shadow. A `Table` is its own panel. Never put a panel inside a panel.
- Only things that float, such as a menu, have a shadow.
- The menu groups pages by the job they belong to. An icon always has its name beside it.
- On a phone, the four pages used most sit in a bar at the bottom, next to the full menu. Wide tables scroll inside themselves. Touch targets are at least 44px high.

**Charts**
- A chart answers one question, starts at zero and prints its numbers. The home page shows how many were absent each day, not a percentage line that never seems to move.

**Motion**
- 150ms colour changes for hover and press. Nothing animates on page load. Reduced-motion settings are respected.

**Words**
- Buttons say what they do: "Add year", not "Submit".
- Errors say what is wrong and what to do next.
- Empty lists say what belongs there and how to add the first one.

## Components

| Need | Use |
|---|---|
| Page title | `PageHeader` |
| Action | `Button`: `default`, `outline`, `ghost`, `destructive`; `pending` while saving |
| Form that saves to the API | `SendForm` with `TextField`, `TextArea` and `SelectField`. It shows errors, progress and success. `onSaved` runs something after saving |
| Other form control | `Field` around `Input`, `Select` or `Textarea` |
| One-click change | `ActionButton`, with `confirm` when it removes something and `goTo` when the page it is on goes away |
| Bringing in a CSV file | `ImportForm`, in three steps: file, columns, classes |
| Search, pages and read-only details | `ListFilter`, `Pager`, `Details` |
| List of records | `Table`, with `numeric` for figures |
| State in a list | `Tag` |
| Result of an action | `Notice` |
| Nothing to show | `Empty` |
| Attendance mark | `Mark`, or `DayMark` when a day has several periods |
| Taking attendance | `MarkForm` |
| Entering numbers down a list, such as marks | `MarksForm` in `exams/[id]/marks`. Enter and the arrow keys move down |
| Switching between academic years | `YearTabs` |
| Moving between the parts of one area, such as Fees or Payroll | `Tabs`, an underlined row |
| Amounts of money | `rupees()` to show, `MoneyField` with the form's `money` to type. Always paise in between |
| Earnings and deductions | `SalaryForm` and `PayslipForm` in `pay-lines.tsx` |
| Finding one person to lend to or place | `PersonPicker`, with the rest of the form shown once someone is chosen |
| Seats or beds taken | `Places` |
| Moving between dates | `DayNav` |
| Group related things | `Panel`; `flush` when it holds a list |
| Identify a school, a person | `Crest`, `Avatar` |
| Page frame | `Shell` when signed in, `Entry` for sign-in and forms, `app/(site)/layout.tsx` for the public website |
| Key numbers above a report | `Figures` |
| A percentage in a list | `Share`, a bar from zero with its number |
| A small copy of the app in a school's look | `Preview` |

Adding a component: check this table, then shadcn/ui (`pnpm dlx shadcn@latest add <name>`; our tokens apply automatically, but remove extra rounding and shadows), then write one. Add it to `/design` and this table. Icons are [Phosphor](https://phosphoricons.com); add new ones to `components/icons.ts`.

## The public website

- It is the product's own look at a larger size: one colour, solid surfaces, no shadows. The visitor picks the colour and types their school's name, and the whole site wears both.
- Product pieces on it are made from the real components in `app/(site)/samples.tsx`, not screenshots, so they follow the colour and stay sharp. Say that names and amounts are invented.
- Write only what is built today. No customers, numbers, prices or promises that aren't real.

## Not included

There is no dark theme. School offices and classrooms are bright places, and a second theme doubles the colours to test. The colours are all tokens, so one can be added later.
