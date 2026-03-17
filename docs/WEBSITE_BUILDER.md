# Website builder: Design

Status: February 2026. This is a plan; nothing here is built.

The builder is a **separate product with its own repository, database and releases**. It knows nothing about schools. The school ERP is its first customer, and any other product can use it the same way. This document lives here until that repository exists, then moves there.

Words used below:

| Word | Meaning |
|---|---|
| Host | A product that uses the builder, such as the school ERP |
| Workspace | One customer of a host, such as one school. It can own several sites |
| Site | One website, with its pages, theme, media and domains |
| Block | One piece of a page: heading, image, gallery, form |
| Section | A ready-made group of blocks, such as a banner |
| Collection | A list of similar records, such as news or staff, that fills pages by itself |

## 1. What it must do well

1. **A beginner gets a good site quickly.** Pick a template, answer a few questions, publish.
2. **A designer isn't held back.** Full control of layout, spacing, type and colour at each screen size.
3. **Nobody can break it.** Every change can be undone, and every published version can be restored.
4. **Published sites are fast and stay up,** even when the editor, the API or the host is down.
5. **Any product can add it** without knowing how it works inside.

Two editing modes serve the first two goals on the same page:

| Mode | Who | What they can change |
|---|---|---|
| Simple (default) | Office staff, owners | Text, pictures, section order, theme choices |
| Advanced | Designers | Everything: layout, styles per screen size, animation, components, data |

## 2. Decisions

| Area | Choice | Why |
|---|---|---|
| Shape | Hosted service with an embeddable editor | Hosts in any language can use it |
| Language | TypeScript for editor, renderer and API | The editor preview and the published page must run the same code. Published pages are plain files, so API speed has little effect on visitors |
| Page format | Our own versioned JSON, checked by a schema | It outlives any editor library. It is the most important thing to get right |
| Editor canvas | Puck (MIT), if it passes the trial in section 12; otherwise our own on dnd-kit | Saves building drag and drop, undo and the preview frame |
| Text editing | Tiptap (MIT) | Mature, and works with live collaboration |
| Live collaboration | Yjs (MIT) | Merges simultaneous edits without losing work |
| Published pages | HTML and CSS files made at publish time, with small scripts only where a block needs one | Fast, cheap and hard to attack |
| Storage | PostgreSQL for data, S3-compatible storage for sites and media | |
| Domains and HTTPS | Caddy with on-demand certificates, behind a replaceable interface | No fee per domain. Cloudflare for SaaS can replace it when sites need a worldwide network |

GrapesJS (BSD) is the other mature editor. It edits raw HTML, which makes theme changes, data binding and safe upgrades harder. Craft.js had no release in the year before this was written.

## 3. System overview

```mermaid
flowchart LR
  H[Host product] -->|server API key| A[Builder API]
  H -->|embeds with short-lived token| E[Editor]
  E --> A
  A --> P[(PostgreSQL)]
  A --> Q[Publish worker]
  Q -->|HTML, CSS, images| S[Site storage]
  V[Visitor] --> G[Edge: Caddy, HTTPS]
  G -->|files| S
  G -->|forms, search| F[Public API]
  F --> P
  A -->|signed webhooks| H
```

- The editor and API are separate from the edge that serves visitors. If the first fails, live sites keep working.
- Visitors only ever reach the edge and a small public API for forms, search and bookings.

Repository layout:

```
packages/
  schema/      page format, checks, upgrades between versions
  blocks/      built-in blocks: fields, look, script if any
  renderer/    page JSON to HTML and CSS; used by editor and publisher
  editor/      the editing screen
  sdk/         client and embed helper for hosts
apps/
  api/         sites, pages, media, domains, forms
  worker/      publishing, images, scheduled jobs
  edge/        Caddy configuration and the public API
templates/     site templates, stored as page JSON
```

## 4. Page format

A page is a tree of blocks. Content, style and data are kept apart, so a template can change without losing text.

```json
{
  "version": 1,
  "root": ["hero"],
  "blocks": {
    "hero": {
      "type": "section",
      "children": ["title"],
      "style": { "base": { "padding": "space.6" }, "tablet": { "padding": "space.8" } }
    },
    "title": {
      "type": "heading",
      "props": { "level": 1, "text": { "en": "Welcome", "hi": "स्वागत है" } },
      "style": { "base": { "colour": "colour.primary" } }
    }
  }
}
```

Rules:

- Styles point to theme values (`colour.primary`), not fixed colours. Changing the theme updates the whole site.
- `base` is the phone layout. Larger screens store only what differs.
- Any text can have one value per language.
- Every block type has a version and an upgrade step, so old pages keep working when a block changes.
- The API refuses anything outside the schema. No HTML or script is stored in blocks.

## 5. Editor

**Canvas**
- Drag, drop, resize and nest blocks; edit text directly on the page
- Real preview at phone, tablet, laptop and wide sizes, plus custom sizes
- Row, column and grid layouts, with free positioning inside a section for advanced users
- Snap lines, spacing handles, multi-select, copy and paste between pages and sites
- Layers panel, undo and redo, keyboard shortcuts, find a block or setting by name
- Autosave, and recovery after a lost connection

**Style**
- Theme: colours, fonts, spacing, corners, buttons, dark version
- Per-block styles for each screen size, and for hover and focus
- Reusable styles, such as "Card title", changed in one place
- Animation: appear on scroll, hover, simple timelines. Always off for visitors who ask for less motion

**Reuse**
- Saved sections, used anywhere
- Components: one master and many copies, each with its own text or picture
- Shared header, footer and announcement bar

**Teamwork**
- Several people editing at once, with cursors
- Comments pinned to a block
- Roles: owner, designer, editor (content only), reviewer
- Approval before publishing, if the site turns it on
- Locked blocks, so an editor can't remove a required notice

**History**
- Drafts, private preview links, scheduled publish and unpublish
- Compare two versions and restore either one

**Checks before publishing**
- Missing picture descriptions, poor contrast, skipped heading levels, broken links, very large pictures, empty titles

## 6. Blocks

| Group | Blocks |
|---|---|
| Basic | Heading, text, button, picture, icon, divider, spacer, list, table, quote |
| Layout | Section, columns, grid, tabs, accordion, slider, pop-up |
| Media | Gallery, video, audio, file download, map |
| Marketing | Banner, features, numbers, testimonials, logos, prices, call to action, countdown |
| Data | Collection list, record page, search, filters, calendar |
| Forms | All field types, file upload, steps, show a field only when needed |
| Site | Menu, language switch, breadcrumbs, social links, cookie notice |
| Host | Blocks added by a product, such as "School notices" |

**Outside code** runs only in a sandboxed frame on a separate domain. It can't read the page, visitors' cookies or the editor. Each host decides whether its customers get it at all.

## 7. Content and data

- **Collections** with custom fields: text, number, date, picture, file, choice, link to another record
- Each collection gets a list page and one page per record, designed once
- Filters, sorting, paging, categories, RSS, CSV import and export
- Blog, events, team, jobs and common questions as ready-made collections
- **Host data:** a host can push records into a read-only collection, such as public notices. The builder stores a copy, so a slow host never slows a site

**Forms**
- Submissions are stored, emailed and sent to the host by webhook
- Hidden trap field, rate limit and optional challenge against spam
- Each form has a consent line and a deletion period

## 8. Templates, theme and AI

- Templates are ordinary sites in page JSON, grouped by business type
- **Changing a template keeps the content.** Sections declare a purpose, such as "banner" or "about", and content moves by purpose. Anything without a match goes to a holding area and is never deleted
- A new site can start from the host's data: name, logo, colours, address and phone

AI helpers come late and are optional. They can draft a first site from a few answers, write or translate text, and suggest picture descriptions. They produce page JSON that passes the same checks as human edits, and nothing is published without a person. Cost is counted and limited per workspace.

## 9. Publishing, speed and search

1. Check the page and take a permanent snapshot.
2. Build only the pages that changed, including pages that use a changed component or record.
3. Upload them under a new version.
4. Switch the site to that version in one step. A failed build changes nothing.

Restoring an old version is only step 4.

Every published page:
- Has pictures in modern formats and several sizes, loaded when needed
- Loads fonts from our servers, not from another company's
- Has a title, description, sharing picture, structured data and canonical address
- Is in the sitemap; redirects are created when an address changes

Targets on a mid-range phone and 4G connection, checked in CI for every template: main content visible within 2.5 seconds, under 100 KB of script, and accessibility checks against WCAG 2.2 AA.

Visitor statistics are cookie-free: views, sources, popular pages and form completions.

## 10. Domains

| Type | How it works |
|---|---|
| Free subdomain | `name.<sites-domain>`. One wildcard DNS record and certificate cover them all |
| Customer's own domain | We show the DNS records to add, check them, then issue HTTPS |
| Buying a domain | Later, through a registrar's reseller API |

Connecting a customer's domain:

1. The customer enters the domain. We show a TXT record that proves ownership, and a CNAME or A record that points to us.
2. A job checks DNS and shows plainly what is wrong or still waiting.
3. Once verified, Caddy asks our API whether the domain is allowed, then gets a certificate. Unknown domains are refused, so nobody can use up our certificate limits.
4. The main address is chosen, `www` or without. The others redirect to it.
5. DNS is checked again regularly. If a domain moves away, we warn the owner and stop serving it, so nobody else can claim the leftover link.

Rules:

- Sites use a **separate registered domain**, never the host's or the editor's. A customer's page must not get near anyone's login.
- That domain is submitted to the Public Suffix List, so browsers stop one customer's site from setting cookies for another.
- Reserved names (`admin`, `mail`, `login`) and lookalike names are blocked.

## 11. Using it from another product

```ts
// Host's server
const { token } = await builder.sessions.create({
  workspace: "customer-123",
  user: { id: "u-9", name: "Asha", role: "editor" },
});
```

```html
<!-- Host's page -->
<site-editor token="..."></site-editor>
```

| Host can | Through |
|---|---|
| Create workspaces, sites and users | Server API |
| Show the editor in its own screens and colours | Embedded frame |
| Add its own blocks and templates | Block package, reviewed and versioned |
| Push data such as notices or products | Server API into read-only collections |
| Receive form entries, publish events | Signed webhooks, retried |
| Limit sites, storage, pages, own domains, AI | Plan limits per workspace |

The builder can also run alone, with its own login and billing, as a product by itself.

## 12. First: a trial of the editor library

Choosing the wrong canvas is the costliest mistake available. Before anything else, build one page in Puck that does all of this:

1. Different styles for phone, tablet and desktop on the same block
2. Blocks nested four levels deep, dragged between levels
3. A component with one master and many copies
4. Text editing on the page with Tiptap, in English and Hindi
5. A 300-block page that still drags smoothly
6. Two people editing at once through Yjs
7. Our page format in and out with nothing lost

Any failure that can't be fixed through Puck's public API means building our own canvas on dnd-kit. The page format, blocks and renderer stay the same either way.

## 13. Security and privacy

- Each workspace's rows are separated by row-level security and by foreign keys that include the workspace, as in the ERP
- Editor tokens are short-lived and tied to one workspace and role
- Strict content security policy on every published site
- Uploads are checked and re-encoded; SVG files are cleaned
- Links to private network addresses are refused wherever the server fetches something
- Abuse: report link, phishing checks at publish time, and quick suspension of a site
- Audit log of edits, publishes, domain and role changes
- Export and delete everything for a workspace

**Children's data.** A host such as the ERP never pushes student names, photos or marks by itself. A person chooses each public item, and the host records the consent.

## 14. Main tables

| Area | Tables |
|---|---|
| Hosts | `hosts`, `api_keys`, `webhooks`, `webhook_deliveries` |
| Workspaces | `workspaces`, `members`, `plan_limits` |
| Sites | `sites`, `themes`, `pages`, `page_versions`, `components`, `redirects` |
| Content | `collections`, `collection_fields`, `records` |
| Media | `media`, `media_sizes` |
| Publishing | `releases`, `release_pages`, `schedules` |
| Domains | `domains`, `domain_checks` |
| Forms | `forms`, `submissions` |
| Teamwork | `comments`, `approvals`, `audit_logs` |

## 15. Build order

| Stage | Contents | Done when |
|---|---|---|
| B0. Trial | Section 12, page format, renderer | The canvas is chosen from evidence |
| B1. Core | Accounts, sites, pages, theme, 20 blocks, undo, preview, media, publishing, subdomains | A person builds and publishes a five-page site alone |
| B2. Ready for hosts | API, embedding, webhooks, limits, forms, 5 templates, own domains | **The ERP offers websites to a school** |
| B3. Content | Collections, blog, events, host data, search, languages, statistics | A news page updates from the ERP without editing |
| B4. Design power | Advanced mode, components, reusable styles, animation, template switching | A designer rebuilds a given site from a picture |
| B5. Teams | Live collaboration, comments, approval, scheduling, version compare | Two people edit one page with no lost work |
| B6. Growth | AI helpers, outside code, host block packages, domain purchase, own login and billing | It is sold without a host |

B2 is the first version customers can use. Everything after it is added to a working product.

## 16. Left out

Each of these is a product by itself: online shop with stock and shipping, member-only pages with visitor accounts, email campaigns, native apps, and importing sites from other builders. The page format doesn't prevent adding them.

## 17. Open decisions

| Question | Needed by | Default |
|---|---|---|
| Product and repository name | B0 | None chosen |
| Domain for customer sites | B1 | None chosen; must be separate from every host |
| Will customers get outside code? | B6 | Off |
| When to move from Caddy to a worldwide network | After B2 | When sites have many visitors outside India, or one server is not enough |
| Price: per site, or included in the host's plan | B2 | Subdomain included; own domain and extra templates cost more |
