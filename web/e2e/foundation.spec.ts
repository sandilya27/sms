import { readFileSync } from "node:fs";
import { expect, type Page, test } from "@playwright/test";

const password = /DemoPassword = "(.+)"/.exec(readFileSync("../api/internal/app/seed.go", "utf8"))![1];

async function signIn(page: Page, who: string) {
  await page.goto("/login");
  await page.getByLabel("Email").fill(`${who}@demo.test`);
  await page.getByLabel("Password").fill(password);
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page).not.toHaveURL("/login");
}

test("signed-out visitors are sent to the login page", async ({ page }) => {
  await page.goto("/academic-years");
  await expect(page).toHaveURL("/login");
});

test("an admin adds a year and sees it in the audit log", async ({ page }) => {
  const name = `Test ${Date.now()}`;
  await signIn(page, "admin");
  await page.getByRole("link", { name: "Academic years" }).first().click();
  await page.getByLabel("Name").fill(name);
  await page.getByLabel("Starts on").fill("2031-04-01");
  await page.getByLabel("Ends on").fill("2030-04-01");
  await page.getByRole("button", { name: "Add year" }).click();
  await expect(page.getByText("The end date must be after the start date.")).toBeVisible();

  await page.getByLabel("Ends on").fill("2032-03-31");
  await page.getByRole("button", { name: "Add year" }).click();
  await expect(page.getByRole("cell", { name })).toBeVisible();

  await page.getByRole("link", { name: "Audit log" }).first().click();
  await expect(page.getByRole("row", { name: new RegExp(name) })).toContainText("Kavita Menon");
});

test("a teacher sees years but can't add one or open the audit log", async ({ page }) => {
  await signIn(page, "teacher");
  await expect(page.getByRole("link", { name: "Audit log" })).toHaveCount(0);
  await page.goto("/academic-years");
  await expect(page.getByRole("cell", { name: "2025–26" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Add year" })).toHaveCount(0);
  await page.goto("/audit-log");
  await expect(page.getByRole("heading", { name: "This page could not be loaded" })).toBeVisible();
});

test("a parent chooses between two schools, on a phone", async ({ page }) => {
  await page.setViewportSize({ width: 375, height: 812 });
  await signIn(page, "parent");
  await page.getByRole("button", { name: /St. Mary's/ }).click();
  await expect(page).toHaveURL("/home");
  await page.getByText("St. Mary's High School").locator("visible=true").click(); // opens the menu
  await page.getByRole("link", { name: "Switch school" }).locator("visible=true").click();
  await page.getByRole("button", { name: /Greenfield/ }).click();
  await expect(page).toHaveURL("/home");
  await expect(page.getByText("Greenfield Public School").locator("visible=true")).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(375);
});

test("the Super Admin sees every school, and can sign out", async ({ page }) => {
  await signIn(page, "owner");
  await expect(page.getByRole("cell", { name: "St. Mary's High School" })).toBeVisible();
  await page.getByRole("button", { name: "Sign out" }).locator("visible=true").click();
  await expect(page).toHaveURL("/login");
  await page.goto("/admin/schools");
  await expect(page).toHaveURL("/login");
});
