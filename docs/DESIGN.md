# Design system

February 2026. The tokens are in [globals.css](../web/src/app/globals.css) and the components in [components/ui](../web/src/components/ui). Run the website and open `/design` to see every piece.

## The idea: Uniform

Every school already has colours. They are on the tie, the badge and the bus. So the app wears them.

- **The frame belongs to the school.** The sidebar and its stripes use the school's two colours. A parent with children in two schools can see at once which one is open.
- **The page belongs to the work.** Everything inside the frame is white, ruled and dense enough for a full class list.
- **The selected menu item is a tab joined to the page**, like the index of a register.

## What the research said

We found little formal research on school software. The evidence is mostly user reviews, vendor guides and design practice, so treat these as sensible starting points to test with real schools.

| Finding | What we do |
|---|---|
| Teachers complain about [too many icons, buttons and windows](https://berkeleyhighjacket.com/2022/features/switch-to-infinite-campus-proves-difficult) | A menu of words, no decorative icons, one main button per view |
| Attendance is faster when [everyone starts present](https://www.albert.io/blog/attendance-quick-take/) and only exceptions are marked | Present is a quiet letter; absent, late and excused are filled in |
| Tables are easier to compare with [right-aligned numbers](https://eui.elastic.co/docs/components/tables/layout-guidelines/) and [equal-width digits](https://data.europa.eu/apps/data-visualisation-guide/table-design-scannability) | `numeric` columns, and equal-width digits everywhere |
| Generated interfaces look alike because they [keep the same default font, components and icons](https://geekyants.com/blog/why-everything-your-ai-builds-looks-the-same) | Our own type, colour and shape, applied over shadcn/ui |

## Rules

**Colour**
1. School colours go on the frame, the year strip and the text selection. Never on buttons or status.
2. Main buttons are ink in every school. In a maroon school, a maroon button would look like a warning.
3. Status colours are the same in every school, and always come with a word or letter.
4. Schools choose from eight tested pairs, not a colour picker. White text has at least 9:1 contrast on every field, and every stripe at least 4.8:1. To add a pair, check it reaches 7:1 and 3:1, then add it to `globals.css`, `colours.tsx` and the `schools` table's check.

**Type**
- One family, [Anek](https://github.com/EkType/Anek), at fixed sizes. It is open source and has matching families for the major Indian scripts, so translated screens can keep the same look.
- Headings are bold and close-set. Body text stops at 65 characters a line.

**Layout**
- No boxes around content. Structure comes from space, a 2px ink rule under table headings, and hairlines between rows.
- Corners are 3px. No shadows on the page; only things that float, such as menus, may have one.
- On a phone the frame becomes a top bar and wide tables scroll inside themselves. Touch targets are at least 44px high.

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
| Form that saves to the API | `SendForm` with `TextField`, `TextArea` and `SelectField`. It shows errors, progress and success |
| Other form control | `Field` around `Input`, `Select` or `Textarea` |
| One-click change | `ActionButton`, with `confirm` when it removes something |
| Bringing in a CSV file | `ImportForm`, in three steps: file, columns, classes |
| Search, pages and read-only details | `ListFilter`, `Pager`, `Details` |
| List of records | `Table`, with `numeric` for figures |
| State in a list | `Tag` |
| Result of an action | `Notice` |
| Nothing to show | `Empty` |
| Attendance mark | `Mark`, or `DayMark` when a day has several periods |
| Taking attendance | `MarkForm` |
| Moving between dates | `DayNav` |
| Identify a school | `Tie` |
| Page frame | `Shell` when signed in, `Entry` when not |

Adding a component: check this table, then shadcn/ui (`pnpm dlx shadcn@latest add <name>`; our tokens apply automatically, but remove extra rounding and shadows), then write one. Add it to `/design` and this table.

## Not included

There is no dark theme. School offices and classrooms are bright places, and a second theme doubles the colours to test. The colours are all tokens, so one can be added later.
