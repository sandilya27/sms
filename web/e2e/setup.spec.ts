import { type ChildProcess, execFileSync, spawn } from "node:child_process";
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { expect, type Page, test } from "@playwright/test";
import { signIn } from "./sign-in";

// The real worker sends the emails, and in development it prints them.
let worker: ChildProcess, printed = "";
const dir = mkdtempSync(join(tmpdir(), "sms-worker-"));
test.beforeAll(() => {
  const program = join(dir, process.platform === "win32" ? "worker.exe" : "worker");
  execFileSync("go", ["build", "-o", program, "."], { cwd: "../api" });
  worker = spawn(program, ["work"], { cwd: "../api" });
  worker.stdout!.on("data", (d) => (printed += d));
});
test.afterAll(async () => {
  await new Promise((stopped) => { worker.on("exit", stopped); worker.kill(); });
  rmSync(dir, { recursive: true, force: true });
});

async function invitationFor(email: string) {
  let link = "";
  await expect(async () => {
    link = new RegExp(`email to ${email} ---[\\s\\S]*?(/invitation#\\S+)`).exec(printed)?.[1] ?? "";
    expect(link).not.toBe("");
  }).toPass({ timeout: 20_000 });
  return link;
}

async function accept(page: Page, email: string, name: string) {
  await page.goto(await invitationFor(email));
  await page.getByLabel("Your name").fill(name);
  await page.getByLabel("Choose a password").fill("a-long-test-password");
  await page.getByRole("button", { name: "Accept invitation" }).click();
  await page.getByRole("link", { name: "Sign in" }).click();
  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Password").fill("a-long-test-password");
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page.getByRole("heading", { name: `Welcome, ${name}.` })).toBeVisible();
}

test("a new school applies, is approved, and gets fully set up", async ({ page, browser }) => {
  test.setTimeout(120_000);
  const run = Date.now().toString(36), school = `Test School ${run}`, email = `head-${run}@demo.test`;

  await page.goto("/apply");
  await page.getByLabel("School name").fill(school);
  await page.getByLabel("City").fill("Pune");
  await page.getByLabel("State").selectOption("Maharashtra");
  await page.getByLabel("Your name").fill("Asha Kulkarni");
  await page.getByLabel("Your email").fill(email);
  await page.getByLabel("Your mobile number").fill("12345");
  await page.getByRole("button", { name: "Send application" }).click();
  await expect(page.getByText("Must be a 10-digit Indian mobile number.")).toBeVisible();
  await page.getByLabel("Your mobile number").fill("98220 12345");
  await page.getByRole("button", { name: "Send application" }).click();
  await expect(page.getByText("Application sent.")).toBeVisible();

  const owner = await (await browser.newContext()).newPage();
  await signIn(owner, "owner");
  await owner.goto("/admin/applications");
  const application = owner.getByRole("listitem").filter({ has: owner.getByRole("heading", { name: school }) });
  await application.getByRole("button", { name: "Approve and invite" }).click();
  await expect(owner.getByRole("heading", { name: school })).toHaveCount(0);

  await accept(page, email, "Asha Kulkarni");

  // The school puts its own colour, motto and logo on everything, its sign-in page included.
  await page.goto("/branding");
  await page.getByText("Teal").click();
  await page.getByLabel("Motto").fill("Work and play");
  await page.getByRole("button", { name: "Save look" }).click();
  await expect(page.getByText("Saved.")).toBeVisible();
  await page.getByLabel("Choose a logo").setInputFiles({ name: "logo.svg", mimeType: "image/svg+xml", buffer: Buffer.from('<svg xmlns="http://www.w3.org/2000/svg" width="900" height="600"><circle cx="450" cy="300" r="280" fill="teal"/></svg>') });
  await expect(page.getByText("Replace logo")).toBeVisible();
  const address = await page.getByRole("link", { name: /^\/s\// }).innerText();
  const visitor = await (await browser.newContext()).newPage();
  await visitor.goto(address);
  await expect(visitor.locator("[data-colours=teal]").first()).toBeVisible();
  await expect(visitor.getByText("Work and play").locator("visible=true")).toBeVisible();
  const logo = visitor.locator("img").locator("visible=true").first();
  await expect.poll(() => logo.evaluate((i: HTMLImageElement) => `${i.naturalWidth}x${i.naturalHeight}`)).toBe("512x341");

  await page.goto("/academic-years");
  const year = new Date().getFullYear();
  await page.getByLabel("Name").fill("This year");
  await page.getByLabel("Starts on").fill(`${year}-01-01`);
  await page.getByLabel("Ends on").fill(`${year}-12-31`);
  await page.getByRole("button", { name: "Add year" }).click();
  await expect(page.getByRole("cell", { name: "This year" })).toBeVisible();

  await page.goto("/classes");
  await page.getByLabel("Class", { exact: true }).fill("5");
  await page.getByRole("button", { name: "Add class" }).click();
  await page.getByLabel("Section").fill("A");
  await page.getByLabel("Seats").fill("2");
  await page.getByRole("button", { name: "Add section" }).click();
  await expect(page.getByRole("link", { name: "Class 5 A" })).toBeVisible();

  await page.goto("/staff/new");
  await page.getByLabel("Full name").fill("Ravi Shah");
  await page.getByLabel("Employee number").fill("T-1");
  await page.getByLabel("Email").fill(`teacher-${run}@demo.test`);
  await page.getByRole("button", { name: "Add person" }).click();
  await page.getByRole("button", { name: "Send invitation" }).click();
  await expect(page.getByText(`Sent to teacher-${run}@demo.test.`)).toBeVisible();

  await page.goto("/classes");
  await page.getByRole("link", { name: "Class 5 A" }).click();
  await page.getByRole("button", { name: "Save teacher" }).click();
  await expect(page.getByRole("listitem").filter({ hasText: "Ravi Shah" })).toContainText("Class teacher");

  // The school makes its timetable and takes attendance in every period.
  await page.goto("/timetable/periods");
  await page.getByLabel("Name").fill("Period 1");
  await page.getByLabel("Starts at").fill("09:00");
  await page.getByLabel("Ends at").fill("09:40");
  await page.getByRole("button", { name: "Add period" }).click();
  await expect(page.getByText("9:00 am to 9:40 am")).toBeVisible();
  await page.goto("/timetable");
  await page.getByRole("link", { name: "Edit lessons" }).click();
  await page.getByLabel("Monday, Period 1").selectOption({ index: 1 });
  await expect(page.getByLabel("Monday, Period 1")).toBeEnabled();
  await page.getByRole("link", { name: "Done" }).click();
  await expect(page.getByRole("region", { name: "Timetable for Class 5 A" })).toContainText("Ravi Shah");
  await page.goto("/settings");
  await page.getByLabel("Student attendance").selectOption("Every period");
  await page.getByRole("button", { name: "Save settings" }).click();
  await expect(page.getByText("Saved.")).toBeVisible();
  await page.goto(`/attendance?date=${year}-01-${String(((8 - new Date(Date.UTC(year, 0, 1)).getUTCDay()) % 7) + 1).padStart(2, "0")}`); // the first Monday
  await expect(page.getByRole("row", { name: /Period 1.*Class 5 A/ })).toContainText("To take");

  // A file from older software: its own headings and class names. A mistake saves nothing.
  const file = (birth: string) => ({ name: "old-software.csv", mimeType: "text/csv", buffer: Buffer.from(
    `Adm No,Student Name,DOB,Sex,Admission Date,Std/Sec,Father's Name,Mother's Name,Mobile No,Bus Stop\n1,Meera Rao,${birth},F,01/06/2022,V-A,Sunil Rao,Rekha Rao,9845011111,Lake Gate\n2,Vik Rao,02/01/2018,M,01/06/2024,Rose,Sunil Rao,Rekha Rao,9845011111,Lake Gate\n`) });
  const next = page.getByRole("button", { name: "Next", exact: true });
  await page.goto("/students/import");
  await page.getByLabel("CSV file").setInputFiles(file("31/02/2016"));
  await next.click();
  await expect(page.getByLabel("DOB goes to")).toHaveValue("dateOfBirth");
  await expect(page.getByLabel("Bus Stop goes to")).toHaveValue("");
  await page.getByLabel("Std/Sec goes to").selectOption("Class");
  await next.click();
  await expect(page.getByLabel("V-A goes to").locator("option:checked")).toHaveText("Class 5 A");
  await expect(page.getByRole("button", { name: "Choose 1 more" })).toBeDisabled();
  await page.getByLabel("Rose goes to").selectOption("Class 5 A");
  await expect(page.getByText("These columns will not be imported:").locator("..")).toContainText("Bus Stop");
  await page.getByRole("button", { name: "Import", exact: true }).click();
  await expect(page.getByRole("cell", { name: "Date of birth must be a date, such as 25/06/2015." })).toBeVisible();

  // The corrected file needs no matching: both choices were remembered.
  await page.getByLabel("CSV file").setInputFiles(file("28/02/2016"));
  await next.click();
  await expect(page.getByLabel("Std/Sec goes to")).toHaveValue("class");
  await next.click();
  await expect(page.getByLabel("Rose goes to").locator("option:checked")).toHaveText("Class 5 A");
  await page.getByRole("button", { name: "Import", exact: true }).click();
  await expect(page.getByText("2 people added.")).toBeVisible();

  // The section is now full.
  await page.goto("/students/new");
  await page.getByLabel("Full name").fill("Late Arrival");
  await page.getByLabel("Admission number").fill("3");
  await page.getByLabel("Date of birth").fill("2016-05-05");
  await page.getByLabel("Gender").selectOption("Female");
  await page.getByLabel("Class").selectOption({ index: 1 });
  await page.getByRole("button", { name: "Add student" }).click();
  await expect(page.getByText("That section is full. It has 2 seats.")).toBeVisible();
  await page.getByLabel("Class").selectOption("");
  await page.getByRole("button", { name: "Add student" }).click();
  await expect(page.getByRole("heading", { name: "Late Arrival" })).toBeVisible();

  // The teacher sees their class and nobody else.
  const teacher = await (await browser.newContext()).newPage();
  await accept(teacher, `teacher-${run}@demo.test`, "Ravi Shah");
  await teacher.goto("/students");
  await expect(teacher.getByRole("link", { name: "Meera Rao" })).toBeVisible();
  await expect(teacher.getByRole("link", { name: "Late Arrival" })).toHaveCount(0);
  await expect(teacher.getByRole("link", { name: "Add student" })).toHaveCount(0);

  // A term: the school sets an exam, the teacher marks it, and publishing makes the report cards.
  await page.goto("/classes");
  await page.getByLabel("Subject").fill("Science");
  await page.getByRole("button", { name: "Add subject" }).click();
  await expect(page.getByRole("listitem").filter({ hasText: "Science" })).toBeVisible();
  await page.goto("/exams");
  await page.getByLabel("Name").fill("Half-yearly");
  await page.getByRole("button", { name: "Add exam" }).click();
  await page.getByRole("link", { name: "Set the papers" }).click();
  await page.getByRole("checkbox", { name: "Science" }).check();
  await page.getByLabel("Exam marks, Science").fill("80");
  await page.getByLabel("Internal marks, Science").fill("20");
  await page.getByLabel("Date, Science").fill(`${year}-01-10`);
  await page.getByLabel("Starts, Science").fill("11:00");
  await page.getByLabel("Ends, Science").fill("09:00");
  await page.getByRole("button", { name: "Save 1 paper" }).click();
  await expect(page.getByText("Must be after the start.")).toBeVisible();
  await page.getByLabel("Ends, Science").fill("13:00");
  await page.getByRole("button", { name: "Save 1 paper" }).click();
  await expect(page.getByText("Saved.")).toBeVisible();

  await teacher.goto("/home");
  await teacher.getByRole("link", { name: /Enter marks for Half-yearly/ }).click();
  await teacher.getByRole("link", { name: /Science 0 of 2/ }).click();
  await teacher.getByLabel("Exam marks, Meera Rao").fill("71.5");
  await teacher.keyboard.press("Enter");
  await expect(teacher.getByLabel("Exam marks, Vik Rao")).toBeFocused();
  await teacher.getByLabel("Vik Rao was absent").check();
  await teacher.getByLabel("Internal marks, Meera Rao").fill("18");
  await teacher.keyboard.press("Enter");
  await teacher.keyboard.type("9");
  await expect(teacher.getByText("2 of 2 entered, 2 not saved")).toBeVisible();
  await teacher.getByRole("button", { name: "Save marks" }).click();
  await expect(teacher.getByText("Saved.")).toBeVisible();
  await teacher.getByRole("link", { name: "Back to Half-yearly" }).click();
  await teacher.getByRole("link", { name: "Class 5 A" }).click();
  await expect(teacher.getByRole("row", { name: /Meera Rao/ })).toContainText("89.5%");
  await teacher.getByLabel("Meera Rao").fill("Curious and careful.");
  await teacher.getByRole("button", { name: "Save remarks" }).click();
  await expect(teacher.getByText("Saved.")).toBeVisible();

  await page.getByRole("link", { name: "Back to Half-yearly" }).click();
  await page.getByRole("button", { name: "Publish results" }).click();
  await page.getByRole("button", { name: "Publish results" }).click();
  await expect(page.getByText("Report cards are with families")).toBeVisible();
  await page.getByRole("link", { name: "Class 5 A" }).click();
  await page.getByRole("link", { name: "Meera Rao" }).click();
  await expect(page.getByText("Curious and careful.")).toBeVisible();
  const pdf = await page.request.get((await page.getByRole("link", { name: "Open PDF" }).getAttribute("href"))!);
  expect(pdf.headers()["content-type"]).toBe("application/pdf");

  // The year ends: Meera stays on and Vik leaves.
  await page.goto("/academic-years");
  await page.getByLabel("Name").fill("Next year");
  await page.getByLabel("Starts on").fill(`${year + 1}-01-01`);
  await page.getByLabel("Ends on").fill(`${year + 1}-12-31`);
  await page.getByRole("button", { name: "Add year" }).click();
  await expect(page.getByRole("cell", { name: "Next year" })).toBeVisible();
  await page.goto("/classes");
  await page.getByRole("link", { name: "Class 5 A" }).click();
  await page.getByRole("link", { name: "Move to next year" }).click();
  await page.getByRole("button", { name: "Copy this year's sections" }).click();
  await page.getByLabel("Next year for Meera Rao").selectOption("Class 5 A again");
  await page.getByLabel("Next year for Vik Rao").selectOption("Leaves the school");
  await expect(page.getByText("1 student will be recorded as left from today.")).toBeVisible();
  await page.getByRole("button", { name: "Save places and leavers" }).click();
  await expect(page.getByText("Saved.")).toBeVisible();
  await expect(page.getByLabel("Next year for Vik Rao")).toHaveCount(0);
  await expect(page.getByLabel("Next year for Meera Rao").locator("option:checked")).toHaveText("Class 5 A again");

  // Suspending the school ends access at once.
  await owner.goto("/admin/schools");
  const row = owner.getByRole("row").filter({ hasText: school });
  await row.getByRole("button", { name: "Suspend" }).click();
  await row.getByRole("button", { name: "Suspend" }).click();
  await expect(row.getByText("Suspended")).toBeVisible();
  await page.goto("/students");
  await expect(page).toHaveURL("/choose-school");
});

test("a parent sees only their own child, on a phone", async ({ page }) => {
  await page.setViewportSize({ width: 375, height: 812 });
  await signIn(page, "parent");
  await page.getByRole("button", { name: /Greenfield/ }).click();
  await expect(page).toHaveURL("/home");
  await page.getByRole("link", { name: "My children" }).last().click();
  await page.getByRole("link", { name: "Aarav Nair" }).click();
  await expect(page.getByRole("heading", { name: "Aarav Nair" })).toBeVisible();
  await expect(page.getByText("Class 5 A").first()).toBeVisible();
  await expect(page.getByRole("button", { name: "Save details" })).toHaveCount(0);
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(375);
});
