import { expect, test } from "@playwright/test";
import { signIn } from "./sign-in";

// These use the demo school and leave it as they found it, apart from today's register.

test("a teacher marks a child absent and the parent is told, on a phone", async ({ page, browser }) => {
  await signIn(page, "teacher");
  await page.goto("/attendance");
  await page.getByRole("link", { name: "Class 5 A" }).click();
  const aarav = page.getByRole("group", { name: "Aarav Nair" });
  const save = page.getByRole("button", { name: /^Save/ });
  await aarav.getByText("P", { exact: true }).click();
  await save.click();
  await expect(page.getByText("Saved.")).toBeVisible();
  await aarav.getByText("A", { exact: true }).click();
  await expect(page.getByText(/1 absent/)).toBeVisible();
  await save.click();
  await expect(page.getByText("Saved.")).toBeVisible();

  const phone = await (await browser.newContext({ viewport: { width: 375, height: 812 } })).newPage();
  await signIn(phone, "parent");
  await phone.getByRole("button", { name: /Greenfield/ }).click();
  await expect(phone).toHaveURL("/home");
  await phone.goto("/notifications");
  await phone.getByRole("link", { name: /Aarav Nair was marked absent/ }).first().click();
  await expect(phone.getByText(/this year:/)).toBeVisible();
  expect(await phone.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(375);

  await page.reload();
  await expect(aarav.getByRole("radio", { name: "Absent" })).toBeChecked();
  await aarav.getByText("P", { exact: true }).click();
  await save.click();
  await expect(page.getByText("Saved.")).toBeVisible();
});

test("a parent asks for leave and the class teacher turns it down", async ({ page, browser }) => {
  const reason = `Test ${Date.now()}`;
  await signIn(page, "parent");
  await page.getByRole("button", { name: /Greenfield/ }).click();
  await expect(page).toHaveURL("/home");
  await page.goto("/leave");
  await page.getByRole("link", { name: "Ask for Aarav Nair" }).click();
  await page.getByLabel("Kind of leave").selectOption("Family");
  await page.getByLabel("First day").fill("2027-02-10");
  await page.getByLabel("Last day").fill("2027-02-09");
  await page.getByLabel("Reason").fill(reason);
  await page.getByRole("button", { name: "Send request" }).click();
  await expect(page.getByText("Can't be before the first day.")).toBeVisible();
  await page.getByLabel("Last day").fill("2027-02-11");
  await page.getByRole("button", { name: "Send request" }).click();
  await expect(page.getByRole("row", { name: new RegExp(reason) })).toContainText("Waiting");

  const teacher = await (await browser.newContext()).newPage();
  await signIn(teacher, "teacher");
  await teacher.goto("/leave");
  const request = teacher.getByRole("listitem").filter({ hasText: reason });
  await request.getByText("Turn down").first().click();
  await request.getByLabel("Reason").fill("Exam week");
  await request.getByRole("button", { name: "Turn down" }).click();
  await expect(request).toHaveCount(0);
  await page.reload();
  await expect(page.getByRole("row", { name: new RegExp(reason) })).toContainText("Exam week");
});

test("an admin posts an announcement and removes it", async ({ page, browser }) => {
  const title = `Test ${Date.now()}`;
  await signIn(page, "admin");
  await page.goto("/announcements");
  await page.getByLabel("For", { exact: true }).selectOption("Staff");
  await page.getByLabel("Title").fill(title);
  await page.getByLabel("Message").fill("Please bring your registers.");
  await page.getByRole("button", { name: "Post announcement" }).click();
  await expect(page.getByRole("heading", { name: title })).toBeVisible();

  const teacher = await (await browser.newContext()).newPage();
  await signIn(teacher, "teacher");
  await teacher.goto("/notifications");
  await expect(teacher.getByRole("link", { name: new RegExp(title) })).toBeVisible();

  const post = page.getByRole("article").filter({ hasText: title });
  await post.getByRole("button", { name: "Remove" }).click();
  await post.getByRole("button", { name: "Remove" }).click();
  await expect(post).toHaveCount(0);
});

test("a student gets a sign-in from the school and chooses their own password", async ({ page, browser }) => {
  await signIn(page, "admin");
  await page.goto("/students?search=Sana+Bose");
  await page.getByRole("link", { name: "Sana Bose" }).click();
  await page.getByRole("button", { name: /Create sign-in|New password/ }).click();
  await expect(page.getByText("Print or copy these now.")).toBeVisible();
  const [, admissionNo, first] = await page.getByRole("region", { name: "Student sign-ins" }).getByRole("cell").allInnerTexts();

  const student = await (await browser.newContext({ viewport: { width: 375, height: 812 } })).newPage();
  await student.goto("/login");
  await student.getByRole("link", { name: "Use your admission number" }).click();
  await student.getByLabel("School code").fill("greenfield");
  await student.getByLabel("Admission number").fill(admissionNo);
  await student.getByLabel("Password").fill(first);
  await student.getByRole("button", { name: "Sign in" }).click();
  await expect(student).toHaveURL("/change-password");
  await student.goto("/students");
  await expect(student).toHaveURL("/change-password");
  await student.getByLabel("Password from your school").fill(first);
  await student.getByLabel("New password").fill("a-long-test-password");
  await student.getByRole("button", { name: "Save password" }).click();
  await expect(student).toHaveURL("/home");
  await student.goto("/timetable");
  await expect(student.getByRole("region", { name: "Timetable for Class 5 A" })).toContainText("Mathematics");
});

test("a parent opens a report card, on a phone", async ({ browser }) => {
  const phone = await (await browser.newContext({ viewport: { width: 375, height: 812 } })).newPage();
  await signIn(phone, "parent");
  await phone.getByRole("button", { name: /Greenfield/ }).click();
  await phone.getByRole("link", { name: "Report card" }).click();
  await expect(phone.getByRole("table", { name: "Marks in Half-yearly" })).toContainText("Mathematics");
  expect(await phone.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(375);
  const pdf = await phone.request.get((await phone.getByRole("link", { name: "Open PDF" }).getAttribute("href"))!);
  expect((await pdf.body()).subarray(0, 5).toString()).toBe("%PDF-");
});
