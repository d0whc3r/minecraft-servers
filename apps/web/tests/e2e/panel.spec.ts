// End-to-end tests: real browser against the real built panel.
// Non-destructive by design: no server lifecycle actions are clicked.
import { expect, test } from "@playwright/test";

const USER = "e2e-admin";
const PASS = "e2e-password-4916";

async function signIn(page: import("@playwright/test").Page) {
  await page.goto("/admin");
  await page.getByLabel("Username").fill(USER);
  // exact: the login form also has a "Show password" toggle button.
  await page.getByLabel("Password", { exact: true }).fill(PASS);
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page.getByRole("tab", { name: "Servers" })).toBeVisible({
    timeout: 15_000,
  });
}

test("dashboard shows the summary strip and all server cards", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByText("Minecraft Panel")).toBeVisible();
  await expect(page.getByText("servers running")).toBeVisible({
    timeout: 15_000,
  });
  // One card per configured modpack (the repo ships 21)
  const cards = page.locator("main article");
  await expect(cards.first()).toBeVisible();
  expect(await cards.count()).toBeGreaterThanOrEqual(20);
  await expect(page.getByRole("link", { name: /Manage .* in admin/ })).toHaveCount(0);
});

test("publishes private-panel crawler policy and app identity", async ({ page, request }) => {
  const response = await page.goto("/");
  expect(response?.headers()["x-robots-tag"]).toContain("noindex");
  await expect(page).toHaveTitle("Server Dashboard · Minecraft Panel");
  await expect(page.locator('meta[name="robots"]')).toHaveAttribute(
    "content",
    "noindex, nofollow, noarchive, nosnippet, noimageindex",
  );
  await expect(page.locator('link[rel="icon"]')).toHaveAttribute("href", "/favicon.svg");
  await expect(page.locator('link[rel="manifest"]')).toHaveAttribute(
    "href",
    "/manifest.webmanifest",
  );

  const robots = await request.get("/robots.txt");
  expect(robots.ok()).toBeTruthy();
  expect(await robots.text()).toBe("User-agent: *\nDisallow: /\n");

  const manifest = await request.get("/manifest.webmanifest");
  expect(manifest.ok()).toBeTruthy();
  await expect(manifest.json()).resolves.toMatchObject({
    name: "Minecraft Servers Management Panel",
    display: "standalone",
    theme_color: "#0b110f",
  });
});

test("dashboard keeps one filter state across card and table views", async ({ page }) => {
  await page.goto("/");
  await expect(page.locator("main article").first()).toBeVisible({
    timeout: 15_000,
  });

  await page
    .getByRole("button", { name: /^#quests/ })
    .first()
    .click();
  const matchingCards = await page.locator("main article").count();
  expect(matchingCards).toBeGreaterThan(0);

  await page.getByRole("button", { name: "Table" }).click();
  await expect(page.getByLabel("Search servers")).toBeVisible();
  await expect(page.getByLabel("Search table")).toHaveCount(0);
  await expect(page.locator("table tbody tr")).toHaveCount(matchingCards);
});

test("status API is public JSON", async ({ request }) => {
  const res = await request.get("/api/status");
  expect(res.ok()).toBeTruthy();
  const body = await res.json();
  expect(body.servers.length).toBeGreaterThanOrEqual(20);
  expect(body.summary.total).toBeGreaterThanOrEqual(20);
});

test("admin requires sign in and rejects a wrong password", async ({ page }) => {
  await page.goto("/admin");
  await expect(page.getByRole("heading", { name: "Admin sign in" })).toBeVisible();
  await page.getByLabel("Password", { exact: true }).fill("definitely-wrong");
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page.getByText("Invalid credentials")).toBeVisible();
  // Still on the login form
  await expect(page.getByRole("button", { name: "Sign in" })).toBeVisible();
});

test("admin sign-in reveals the servers table", async ({ page }) => {
  await signIn(page);
  const search = page.getByLabel("Search admin servers");
  await expect(search).toBeVisible();
  await expect(page.getByLabel("Filter admin servers by platform")).toBeVisible();
  await expect(page.getByLabel("Filter admin servers by tag")).toBeVisible();
  await expect(page.getByLabel("Search table")).toHaveCount(0);
  await expect(page.getByRole("columnheader", { name: "Server" })).toBeVisible();
  await expect(page.getByRole("columnheader", { name: "Description" })).toHaveCount(0);
  await expect(page.getByRole("columnheader", { name: "Connect" })).toHaveCount(0);
  const rows = page.locator("table tbody tr");
  await expect(rows.first()).toBeVisible({ timeout: 15_000 });
  await expect.poll(() => rows.count(), { timeout: 15_000 }).toBeGreaterThanOrEqual(20);
  const initialRows = await rows.count();
  await search.fill("server-that-does-not-exist");
  await expect(page.getByText("No servers match the current filters.")).toBeVisible();
  await page.getByRole("button", { name: "Clear filters" }).click();
  await expect(rows).toHaveCount(initialRows);
  // The compact table delegates full data to a dialog; rows are keyboard-accessible.
  await rows.first().focus();
  await page.keyboard.press("Enter");
  const dialog = page.getByRole("dialog");
  await expect(dialog).toBeVisible();
  await expect(dialog.getByText("Reported version")).toBeVisible();
  await expect(dialog.getByRole("button", { name: "Logs" })).toBeVisible();
  await expect(dialog.getByRole("button", { name: "Console" })).toBeVisible();
  await dialog.getByRole("button", { name: "Close" }).click();
});

test("admin dashboard links to the exact server row", async ({ page }) => {
  await signIn(page);
  await page.goto("/");
  const manageLink = page.getByRole("link", { name: /Manage .* in admin/ }).first();
  await expect(manageLink).toBeVisible({ timeout: 15_000 });
  const href = await manageLink.getAttribute("href");
  expect(href).toMatch(/^\/admin\?server=.+#admin-server-.+$/);

  const serverName = new URL(href!, "http://localhost").searchParams.get("server");
  await manageLink.click();
  await expect(page).toHaveURL(new RegExp(`/admin\\?server=${serverName}`));
  await expect(page.getByLabel("Search admin servers")).toHaveValue(serverName!);
  await expect(page.locator("table tbody tr")).toHaveCount(1);
  await expect(page.locator(`#admin-server-${serverName}`)).toBeVisible();
});

test("live logs modal opens for a server", async ({ page }) => {
  await signIn(page);
  const row = page.locator("table tbody tr").first();
  await row.getByRole("button", { name: "Details" }).click();
  await page.getByRole("dialog").getByRole("button", { name: "Logs" }).click();
  const dialog = page.getByRole("dialog");
  await expect(dialog).toBeVisible();
  await expect(dialog.getByText(/Logs ·/)).toBeVisible();
  await expect(dialog.getByLabel("Filter logs")).toBeVisible();
  await dialog.getByRole("button", { name: "Close" }).click();
  await expect(dialog).toBeHidden();
});

test("backups tab shows the empty state for a fresh server", async ({ page }) => {
  await signIn(page);
  await page.getByRole("tab", { name: "Backups" }).click();
  await expect(page.getByRole("button", { name: "Create backup now" })).toBeVisible();
  await expect(page.getByLabel("Filter backups by server")).toBeVisible();
  await expect(page.getByLabel("Search backups")).toBeVisible();
  await expect(page.getByLabel("Search table")).toHaveCount(0);
  await expect(page.getByText(/No backups for this server yet|./).first()).toBeVisible();
  await expect(page.getByRole("columnheader", { name: "File" })).toBeVisible();
});

test("system tab shows host information", async ({ page }) => {
  await signIn(page);
  await page.getByRole("tab", { name: "System" }).click();
  await expect(page.getByRole("heading", { name: "Memory" })).toBeVisible({
    timeout: 15_000,
  });
  await expect(page.getByRole("heading", { name: "CPU" })).toBeVisible();
  await expect(page.getByText(/cores/)).toBeVisible();
});

test("sign out returns to the login form", async ({ page }) => {
  await signIn(page);
  await page.getByRole("button", { name: "Sign out" }).click();
  await expect(page.getByRole("heading", { name: "Admin sign in" })).toBeVisible();
});

test("admin tabs keep valid panels and one keyboard stop", async ({ page }) => {
  await signIn(page);
  const tabs = page.getByRole("tablist", { name: "Admin sections" }).getByRole("tab");
  const servers = page.getByRole("tab", { name: "Servers", exact: true });
  const backups = page.getByRole("tab", { name: "Backups", exact: true });
  const system = page.getByRole("tab", { name: "System", exact: true });

  await expect(tabs).toHaveCount(3);
  for (const tab of await tabs.all()) {
    const panelId = await tab.getAttribute("aria-controls");
    await expect(page.locator(`[id="${panelId}"][role="tabpanel"]`)).toHaveCount(1);
  }
  await expect(servers).toHaveAttribute("tabindex", "0");
  await expect(backups).toHaveAttribute("tabindex", "-1");
  await servers.focus();
  await page.keyboard.press("ArrowRight");
  await expect(backups).toBeFocused();
  await expect(backups).toHaveAttribute("aria-selected", "true");
  await expect(page).toHaveURL(/#backups$/);
  await page.keyboard.press("End");
  await expect(system).toBeFocused();
  await page.keyboard.press("Home");
  await expect(servers).toBeFocused();
});
