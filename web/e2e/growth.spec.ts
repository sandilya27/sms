import { expect, test } from "@playwright/test";
import { signIn } from "./sign-in";

test("a visitor sees the site in their own school's name and colour, on a phone", async ({ browser }) => {
  const page = await (await browser.newContext({ viewport: { width: 375, height: 812 } })).newPage();
  await page.goto("/");
  await page.getByLabel("Your school's name").fill("Shanti Niketan Vidyalaya");
  await expect(page.getByRole("heading", { name: "One day at Shanti Niketan Vidyalaya" })).toBeVisible();
  const colour = () => page.getByRole("link", { name: "Apply for your school" }).first().evaluate((e) => getComputedStyle(e).color);
  const before = await colour();
  await page.getByTitle("Maroon").click();
  await expect.poll(colour).not.toBe(before);
  for (const [link, heading] of [["Features", "Everything it does"], ["Safety", "How your school's records are protected"]]) {
    await page.getByRole("navigation", { name: "Main" }).getByRole("link", { name: link }).click();
    await expect(page.getByRole("heading", { level: 1, name: heading })).toBeVisible();
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(375);
  }
  await page.getByRole("link", { name: "Sign in" }).click();
  await expect(page).toHaveURL("/login");
  expect(await (await page.request.get("/robots.txt")).text()).toContain("Disallow: /\n");
});

test("each leader gets the reports for their role", async ({ page, browser }) => {
  await signIn(page, "principal");
  await page.goto("/reports");
  await expect(page.getByRole("heading", { name: "Attendance report" })).toBeVisible();
  await page.getByLabel("Low is below (%)").fill("100");
  await page.getByRole("button", { name: "Show" }).click();
  await expect(page.getByRole("heading", { name: "Students below 100%" })).toBeVisible();
  const file = await page.request.get((await page.getByRole("link", { name: "Download every student" }).getAttribute("href"))!);
  expect(await file.text()).toContain("Aarav Nair");
  const tabs = page.getByRole("navigation", { name: "Reports" });
  await tabs.getByRole("link", { name: "Exams" }).click();
  await page.getByRole("link", { name: "Class 5 A" }).click();
  await expect(page.getByRole("heading", { name: "Class 5 A, by subject" })).toBeVisible();

  const office = await (await browser.newContext()).newPage();
  await signIn(office, "accounts");
  await office.goto("/reports");
  await expect(office.getByRole("heading", { name: "Fee report" })).toBeVisible();
  await expect(office.getByRole("navigation", { name: "Reports" }).getByRole("link")).toHaveCount(1);
});

// Both invitations are withdrawn again, so the demo admins stay.
test("an admin can hand over, and the platform can replace the admins", async ({ page, browser }) => {
  const email = `next-${Date.now()}@demo.test`;
  await signIn(page, "admin");
  await page.goto("/accounts");
  await page.getByLabel("New admin's email").fill(email);
  await page.getByRole("button", { name: "Send the invitation" }).click();
  const row = page.getByRole("row", { name: new RegExp(email) });
  await expect(row).toContainText("Takes over from Kavita Menon");
  await row.getByRole("button", { name: "Withdraw" }).click();
  await row.getByRole("button", { name: "Withdraw" }).click();
  await expect(row).toHaveCount(0);

  const boss = await (await browser.newContext()).newPage();
  await signIn(boss, "owner");
  await boss.goto("/admin/schools");
  const school = boss.getByRole("row", { name: /Greenfield/ });
  await school.getByText("Replace its admins").click();
  await school.getByLabel("New admin's email").fill(email);
  await school.getByLabel("Reason").fill("Test");
  await school.getByRole("button", { name: "Send takeover" }).click();
  await expect(school).toContainText(`${email} has not accepted yet`);

  // The school can see it, but not stop it.
  await page.reload();
  await expect(row).toContainText("Will replace every school admin");
  await expect(row.getByRole("button", { name: "Withdraw" })).toHaveCount(0);

  await school.getByRole("button", { name: "Withdraw takeover" }).click();
  await school.getByRole("button", { name: "Withdraw takeover" }).click();
  await expect(school).not.toContainText("Takeover waiting");
});
