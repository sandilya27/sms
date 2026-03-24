import { expect, test } from "@playwright/test";
import { signIn } from "./sign-in";

const tomorrow = () => new Date(Date.now() + 86400000).toLocaleDateString("en-CA", { timeZone: "Asia/Kolkata" });

test("a family applies on a phone, and the school offers a place", async ({ page, browser }) => {
  test.slow();
  const name = `Test Child ${Date.now()}`, mobile = "98" + String(Date.now()).slice(-8);
  const phone = await (await browser.newContext({ viewport: { width: 375, height: 812 } })).newPage();
  await phone.goto("/s/greenfield");
  await phone.getByRole("link", { name: /Apply for a place/ }).click();
  await phone.getByLabel("Child's full name").fill(name);
  await phone.getByLabel("Class wanted").selectOption({ label: "Class 1" });
  await phone.getByLabel("Date of birth").fill("2019-06-04");
  await phone.getByLabel("Gender").selectOption("Female");
  await phone.getByLabel("Parent's or guardian's name").fill("Test Parent");
  await phone.getByLabel("Relation to the child").selectOption("Mother");
  await phone.getByLabel("Mobile number").fill("12345");
  await phone.getByRole("checkbox").check();
  await phone.getByRole("button", { name: "Send application" }).click();
  await expect(phone.getByText("Must be a 10-digit Indian mobile number.")).toBeVisible();
  await phone.getByLabel("Mobile number").fill(mobile);
  await phone.getByRole("button", { name: "Send application" }).click();
  const number = (await phone.getByText(/^APP-\d+$/).textContent())!;
  expect(await phone.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(375);

  await signIn(page, "principal");
  await page.goto(`/admissions?search=${number}`);
  await page.getByRole("link", { name }).click();
  await page.getByRole("button", { name: "Start reviewing" }).click();
  await expect(page.getByRole("main").getByText("In review").first()).toBeVisible();
  await page.getByText("Offer a place", { exact: true }).first().click();
  await page.getByLabel("Accept by").fill(tomorrow());
  await page.getByLabel("Message to the family").locator("visible=true").fill("Welcome to the school");
  await page.getByLabel("Note for the school").locator("visible=true").fill("Private remark");
  await page.getByRole("button", { name: "Offer a place" }).click();
  await expect(page.getByRole("heading", { name: "Enrol this child" })).toBeVisible();

  await expect(phone.getByLabel("Application number")).toHaveValue(number);
  await phone.getByLabel("Mobile number").fill(mobile);
  await phone.getByRole("button", { name: "Show my application" }).click();
  await expect(phone.getByText("Welcome to the school")).toBeVisible();
  await expect(phone.getByText("Private remark")).toHaveCount(0);

  // Close it, so the demo keeps its seats.
  await page.getByText("The family no longer wants it").click();
  await page.getByRole("button", { name: "Close application" }).click();
  await expect(page.getByRole("heading", { name: "This application is closed" })).toBeVisible();
});

test("the accountant changes a draft month, and staff see only approved payslips", async ({ page, browser }) => {
  test.slow();
  await signIn(page, "accounts");
  await page.goto("/payroll");
  await page.getByRole("button", { name: "Start" }).click(); // the newest month not started
  await expect(page.getByRole("heading", { name: /^Payroll for/ })).toBeVisible();
  const month = page.url();
  await page.getByRole("link", { name: "Daniel Roy" }).click();
  await page.getByRole("button", { name: "Add an earning" }).click();
  await page.getByLabel("Earnings, name").fill("Exam duty");
  await page.getByLabel("Exam duty, rupees").fill("1,250.50");
  await page.getByRole("button", { name: "Save changes" }).click();
  await expect(page.getByRole("table", { name: "Earnings" }).getByText("₹1,250.50")).toBeVisible();
  const slip = page.url();

  // Nobody changes their own pay.
  await page.goto(month);
  await page.getByRole("link", { name: "Meera Joshi" }).click();
  await expect(page.getByText(/can't change your own pay/)).toBeVisible();

  const teacher = await (await browser.newContext({ viewport: { width: 375, height: 812 } })).newPage();
  await signIn(teacher, "teacher");
  await teacher.goto(slip);
  await expect(teacher.getByRole("heading", { name: "Not found" })).toBeVisible();
  await teacher.goto("/payslips");
  await expect(teacher.getByRole("heading", { name: "My payslips" })).toBeVisible();
  expect(await teacher.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(375);

  await page.goto(month);
  await page.getByRole("button", { name: "Remove draft" }).click();
  await page.getByRole("button", { name: "Remove draft" }).click();
  await expect(page).toHaveURL("/payroll");
});
