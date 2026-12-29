import { expect, test } from "@playwright/test";
import { qbitPort } from "../fakes/ports.mjs";
import { api } from "../helpers/api.ts";
import { owner, signIn } from "../helpers/helpers.ts";

// #3433: when Import wants the password again, the box opens where Import was
// pressed, and the import goes on once it is confirmed.
test("Import asks for the password in a pop-up", async ({ page }) => {
  await signIn(page, owner());
  const call = await api(page);
  const address = `http://127.0.0.1:${qbitPort}`;
  const forget = async () => {
    for (const x of (await (await call("GET", "/migrate/snapshots")).json()).snapshots ?? []) await call("DELETE", `/migrate/snapshots/${x.id}`);
  };
  await forget();
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("/settings/move");
  await page.getByRole("button", { name: "Add an app" }).first().click();
  const add = page.getByRole("dialog", { name: /^Add an app$/ });
  await add.getByLabel("App", { exact: true }).selectOption("qbittorrent");
  await add.getByLabel("Address", { exact: true }).fill(address);
  await add.locator("#move-user").fill("admin");
  await add.locator("#move-pass").fill("made-up-pass");
  await add.getByRole("button", { name: "Add qBittorrent" }).click();
  await expect(add).toBeHidden();
  await page.locator("#move-primary").click();

  // The first start is turned back as an old password check would be.
  let asked = false;
  await page.route("**/api/v1/migrate/moves", (r) => {
    if (r.request().method() !== "POST" || asked) return r.continue();
    asked = true;
    return r.fulfill({ status: 403, json: { error: "confirm your local password again", code: "reauth" } });
  });
  const start = async () => {
    await page.locator("#move-primary").click();
    await page.getByRole("dialog", { name: "Import 1 item?" }).getByRole("button", { name: "Import", exact: true }).click();
  };
  await start();
  const box = page.getByRole("dialog", { name: "Confirm your password" });
  await expect(box.locator("input[type=password]:visible")).toBeInViewport();
  await expect(page.locator("#settings-reauth")).toHaveCount(0);

  // Closing it starts nothing, and pressing Import asks again.
  await box.getByRole("button", { name: "Close" }).click();
  await expect(box).toBeHidden();
  asked = false;
  await start();
  await box.locator("input[type=password]:visible").fill(owner().password);
  await box.getByRole("button", { name: "Confirm", exact: true }).click();
  await expect(page.getByTestId("done-result")).toContainText("Imported", { timeout: 30_000 });

  for (const d of (await (await call("GET", "/downloaders")).json()).downloaders ?? []) if (d.url === address) await call("DELETE", `/downloaders/${d.id}`);
  await forget();
});
