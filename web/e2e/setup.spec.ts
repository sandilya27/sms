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
  await expect(page.getByText(`Welcome, ${name}.`)).toBeVisible();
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

  await page.goto("/settings");
  await page.getByText("Teal").click();
  await page.getByRole("button", { name: "Save settings" }).click();
  await expect(page.locator("[data-colours=teal]").first()).toBeVisible();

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

  // A file with a mistake saves nothing; the corrected one saves everyone.
  const file = (rows: string) => ({ name: "students.csv", mimeType: "text/csv", buffer: Buffer.from("Admission no,Name,Date of birth,Gender,Admitted on,Class,Section,Guardian name,Guardian phone\n" + rows) });
  await page.goto("/students/import");
  await page.getByLabel("CSV file").setInputFiles(file("1,Meera Rao,31/02/2016,F,01/06/2022,5,A,Rekha Rao,9845011111\n2,Vik Rao,02/01/2018,M,01/06/2024,5,A,Rekha Rao,9845011111\n"));
  await page.getByRole("button", { name: "Import" }).click();
  await expect(page.getByRole("cell", { name: "Date of birth must be a date, such as 25/06/2015." })).toBeVisible();
  await page.getByLabel("CSV file").setInputFiles(file("1,Meera Rao,28/02/2016,F,01/06/2022,5,A,Rekha Rao,9845011111\n2,Vik Rao,02/01/2018,M,01/06/2024,5,A,Rekha Rao,9845011111\n"));
  await page.getByRole("button", { name: "Import" }).click();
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
