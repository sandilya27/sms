import { readFileSync } from "node:fs";
import { expect, type Page } from "@playwright/test";

const password = /DemoPassword = "(.+)"/.exec(readFileSync("../api/internal/app/seed.go", "utf8"))![1];

export async function signIn(page: Page, who: string) {
  await page.goto("/login");
  await page.getByLabel("Email").fill(`${who}@demo.test`);
  await page.getByLabel("Password").fill(password);
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page).not.toHaveURL("/login");
}
