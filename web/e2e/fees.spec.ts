import { expect, test } from "@playwright/test";
import { signIn } from "./sign-in";

// These bill one demo student, then put the balance back to nothing.

test("the office bills a child and the parent pays online, on a phone", async ({ page, browser }) => {
  test.slow(); // four people's worth of pages
  const title = `Test ${Date.now()}`;
  await signIn(page, "accounts");
  await page.getByRole("searchbox", { name: /student/i }).first().fill("Aarav Nair");
  await page.keyboard.press("Enter");
  await page.getByRole("link", { name: "Aarav Nair" }).click();
  await page.getByRole("main").getByRole("link", { name: "Fees", exact: true }).click();
  await page.getByLabel("What it is for").fill(title);
  await page.getByLabel("Rupees").fill("1,250.50");
  await page.getByLabel("Due date").fill("2027-03-01");
  await page.getByRole("button", { name: "Send invoice" }).click();
  await expect(page.getByRole("heading", { name: title })).toBeVisible();
  const invoice = page.url();

  // Part in cash at the counter.
  await page.getByLabel("Rupees").first().fill("250.50");
  await page.getByRole("button", { name: "Record payment" }).click();
  await expect(page.getByText("Up to ₹1,000", { exact: true })).toBeVisible();

  const phone = await (await browser.newContext({ viewport: { width: 375, height: 812 } })).newPage();
  await signIn(phone, "parent");
  await phone.getByRole("button", { name: /Greenfield/ }).click();
  await expect(phone).toHaveURL("/home");
  await phone.goto("/notifications");
  await phone.getByRole("link", { name: new RegExp(title) }).click();
  await phone.getByRole("button", { name: "Pay ₹1,000 online" }).click();
  await expect(phone.getByRole("heading", { name: "Pay ₹1,000" })).toBeVisible();
  await phone.getByRole("button", { name: "Make the payment fail" }).click();
  await expect(phone.getByText(/no money was taken/)).toBeVisible();
  await phone.getByRole("button", { name: "Pay ₹1,000 online" }).click();
  await phone.getByRole("button", { name: "Pay successfully" }).click();
  await expect(phone.getByText(/Your payment has arrived/)).toBeVisible();
  expect(await phone.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(375);
  const receipt = await phone.request.get((await phone.getByRole("link", { name: /^Receipt/ }).last().getAttribute("href"))!);
  expect(receipt.headers()["content-type"]).toBe("application/pdf");
  await expect(phone.getByRole("button", { name: "Record payment" })).toHaveCount(0);

  // The office sees it, and gives both payments back.
  await page.goto(invoice);
  await expect(page.getByText("Paid", { exact: true }).first()).toBeVisible();
  for (const left of [1, 0]) {
    await page.getByText("Refund or returned payment").first().click();
    await page.getByRole("textbox", { name: "Reason" }).first().fill("Test");
    await page.getByRole("button", { name: "Record refund" }).first().click();
    await expect(page.getByText("Refund or returned payment")).toHaveCount(left);
  }
  await page.getByText("Void this invoice").click();
  await page.getByRole("textbox", { name: "Reason" }).fill("Test");
  await page.getByRole("button", { name: "Void invoice" }).click();
  await expect(page.getByText("This invoice is void: Test")).toBeVisible();
});

test("a month's totals can be checked and downloaded", async ({ page }) => {
  await signIn(page, "accounts");
  await page.goto("/fees/collections?month=2026-04");
  const all = page.getByRole("region", { name: "Totals for April 2026" }).getByRole("row", { name: /^All methods/ });
  const net = (await all.getByRole("cell").last().innerText()).replace(/[₹,]/g, "");
  const file = await page.request.get((await page.getByRole("link", { name: "Download for a spreadsheet" }).getAttribute("href"))!);
  const sum = (await file.text()).trim().split("\n").slice(1).reduce((n, line) => n + Math.round(Number(line.split(",").at(-1)) * 100), 0);
  expect(sum).toBeGreaterThan(0);
  expect(sum).toBe(Math.round(Number(net) * 100));
});
