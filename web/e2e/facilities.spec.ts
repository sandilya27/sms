import { expect, test } from "@playwright/test";
import { signIn } from "./sign-in";

test("the librarian adds a book, lends it and takes it back", async ({ page }) => {
  const title = `Test Book ${Date.now()}`, number = `T${Date.now()}`;
  await signIn(page, "staff"); // staff with the library duty
  await page.goto("/library/new");
  await page.getByLabel("Title").fill(title);
  await page.getByLabel("Or their own numbers").fill(number);
  await page.getByRole("button", { name: "Add book" }).click();
  await expect(page.getByRole("heading", { name: title })).toBeVisible();
  await expect(page.getByText("On the shelf")).toBeVisible();

  await page.getByRole("navigation", { name: "Main" }).getByRole("link", { name: "Library" }).click();
  await page.getByRole("link", { name: "Lend and return" }).click();
  await page.getByLabel("Student or staff member").fill("daniel");
  await page.getByRole("button", { name: /Daniel Roy/ }).click();
  await page.getByLabel("Number in the book").first().fill("no-such-copy");
  await page.getByRole("button", { name: "Lend" }).click();
  await expect(page.getByText("Isn't in the library.")).toBeVisible();
  await page.getByLabel("Number in the book").first().fill(number.toLowerCase());
  await page.getByRole("button", { name: "Lend" }).click();
  await expect(page.getByText(`${title}, due back on`)).toBeVisible();

  await page.getByLabel("Number in the book").last().fill(number);
  await page.getByRole("button", { name: "Take back" }).click();
  await expect(page.getByText(`${title} is back from Daniel Roy.`)).toBeVisible();
  await expect(page.getByRole("link", { name: "Transport" })).toHaveCount(0); // the duty opens the library only
});

test("a route gets a rider, and a hostel gets a student", async ({ page, browser }) => {
  test.slow();
  const stamp = String(Date.now()).slice(-6);
  await signIn(page, "admin");
  await page.goto("/transport/new");
  await page.getByLabel("Route name").fill(`Test Route ${stamp}`);
  await page.getByLabel("Seats for students").fill("1");
  await page.getByLabel("Stop 1", { exact: true }).fill("Clock Tower");
  await page.getByLabel("Morning").fill("07:05");
  await page.getByRole("button", { name: "Add a stop" }).click();
  await page.getByLabel("Stop 2", { exact: true }).fill("Old Bridge");
  await page.getByRole("button", { name: "Move stop 2 up" }).click();
  await page.getByRole("button", { name: "Add route" }).click();
  await expect(page.getByRole("heading", { name: `Test Route ${stamp}` })).toBeVisible();
  await expect(page.getByRole("heading", { level: 3 })).toHaveText(["Old Bridge", "Clock Tower"]);

  // Rows end with the admission number for someone who has neither a seat nor a bed, so the demo's own places stay as they are.
  await page.getByLabel("Student", { exact: true }).fill("khan");
  const free = page.getByRole("main").locator("ul button").filter({ hasText: /G-\d{4}$/ }).first();
  await free.waitFor();
  const name = (await free.locator("span").first().textContent())!;
  await free.click();
  await page.getByLabel("Stop", { exact: true }).selectOption("Clock Tower");
  await page.getByRole("button", { name: "Give a seat" }).click();
  await expect(page.getByText("Full")).toBeVisible();
  await expect(page.getByText(`Saved for ${name}.`)).toBeVisible();
  await page.getByRole("button", { name: "Remove", exact: true }).click();
  await page.getByRole("button", { name: "Remove", exact: true }).click();
  await expect(page.getByText("Nobody gets on here.")).toHaveCount(2);
  await page.getByRole("button", { name: "Remove route" }).click();
  await page.getByRole("button", { name: "Remove route" }).click();
  await expect(page).toHaveURL("/transport");

  await page.goto("/hostel/new");
  await page.getByLabel("Name").fill(`Test House ${stamp}`);
  await page.getByLabel("For").selectOption("Girls and boys");
  await page.getByRole("button", { name: "Add hostel" }).click();
  await page.getByLabel("Room names or numbers").fill("1, 2");
  await page.getByRole("button", { name: "Add rooms" }).click();
  await page.getByLabel("Student", { exact: true }).fill("khan");
  await free.click();
  await page.getByRole("button", { name: "Move in" }).click();
  await expect(page.getByText("5 free of 6 beds")).toBeVisible();
  await page.getByText("Move out").first().click();
  await page.getByRole("button", { name: "Move out" }).click();
  await expect(page.getByText("Students who moved out (1)")).toBeVisible();
  await page.getByRole("button", { name: "Remove hostel" }).click();
  await page.getByRole("button", { name: "Remove hostel" }).click();
  await expect(page).toHaveURL("/hostel");

  const phone = await (await browser.newContext({ viewport: { width: 375, height: 812 } })).newPage();
  await signIn(phone, "student");
  for (const [path, text] of [["/transport", "Ravi Gowda"], ["/library/loans", "The Blue Umbrella"], ["/library", "Malgudi Days"], ["/hostel", "Not in a hostel"]]) {
    await phone.goto(path);
    await expect(phone.getByRole("main").getByText(text).first()).toBeVisible();
    expect(await phone.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(375);
  }
});
