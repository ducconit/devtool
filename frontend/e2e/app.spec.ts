import { test, expect } from "@playwright/test";

test.describe("DevTool Project-Centric Isolated Workspace E2E", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/");
  });

  test("1. Initial page load renders 240px collapsible sidebar, 44px Context Header seam, clean empty state, and status bar", async ({ page }) => {
    const rail = page.getByTestId("project-rail");
    const railHeader = page.getByTestId("project-rail-header");
    const mainHeader = page.locator("header");

    await expect(rail).toBeVisible();
    await expect(railHeader).toBeVisible();
    await expect(mainHeader).toBeVisible();

    const railBox = await rail.boundingBox();
    const railHeaderBox = await railHeader.boundingBox();
    const headerBox = await mainHeader.boundingBox();
    expect(railBox).not.toBeNull();
    expect(railHeaderBox).not.toBeNull();
    expect(headerBox).not.toBeNull();

    // Collapsible workstation sidebar is 240px wide when open, and both top headers align on exact 44px seam
    expect(Math.round(railBox!.width)).toBe(240);
    expect(Math.round(railHeaderBox!.height)).toBe(44);
    expect(Math.round(headerBox!.height)).toBe(44);
    expect(Math.round(railHeaderBox!.y + railHeaderBox!.height)).toBe(Math.round(headerBox!.y + headerBox!.height));

    // Zero fake seed projects: starts cleanly with empty project prompt
    await expect(page.getByTestId("active-project-name")).toHaveText("No Project Selected");
    await expect(page.getByTestId("empty-projects-rail")).toBeVisible();
    await expect(page.getByTestId("workspace-empty-state")).toBeVisible();
    await expect(page.getByTestId("workspace-status-bar")).toBeVisible();
    await expect(page.getByText("Inspector & Monitor")).toHaveCount(0);
  });

  test("2. Creating and switching projects isolates domain, branch, runtime, and linked services", async ({ page }) => {
    // Create first project with linked PostgreSQL
    await page.getByTestId("add-project-btn").click();
    await page.getByTestId("new-project-name-input").fill("shop-api");
    await page.getByTestId("project-link-svc-global-postgres").click();
    await page.getByTestId("create-project-submit-btn").click();

    await expect(page.getByTestId("active-project-name")).toHaveText("shop-api");
    await expect(page.getByTestId("active-project-domain")).toHaveCount(0);
    await expect(page.getByTestId("project-info-card")).toContainText("http://shop-api.test");
    await expect(page.getByTestId("project-linked-services-card")).toContainText("PostgreSQL");

    // Create second project with linked Redis and no PostgreSQL
    await page.getByTestId("add-project-btn").click();
    await page.getByTestId("new-project-name-input").fill("billing-api");
    await page.getByTestId("new-project-code-input").fill("BL");
    await page.getByTestId("project-link-svc-global-redis").click();
    await page.getByTestId("create-project-submit-btn").click();

    await expect(page.getByTestId("active-project-name")).toHaveText("billing-api");
    await expect(page.getByTestId("project-linked-services-card")).toContainText("Redis");
    await expect(page.getByTestId("project-service-row-global-postgres")).toHaveCount(0);

    // Switch back to shop-api
    await page.getByTestId("project-pill-shop-api").click();
    await expect(page.getByTestId("active-project-name")).toHaveText("shop-api");
    await expect(page.getByTestId("project-service-row-global-postgres")).toBeVisible();
    await expect(page.getByTestId("project-service-row-global-redis")).toHaveCount(0);
  });

  test("3. Project Detail view: link/unlink workstation services, toggle container, and delete project", async ({ page }) => {
    await page.getByTestId("empty-create-project-btn").click();
    await page.getByTestId("new-project-name-input").fill("core-api");
    await page.getByTestId("create-project-submit-btn").click();

    await expect(page.getByTestId("workspace-telemetry-ribbon")).toBeVisible();
    await expect(page.getByTestId("project-info-card")).toContainText("core-api");

    // Link Redis -> appears in linked services -> toggle ON -> persists
    await page.getByTestId("link-service-btn-global-redis").click();
    await expect(page.getByTestId("project-service-row-global-redis")).toBeVisible();
    const redisToggle = page.getByTestId("project-service-toggle-global-redis");
    await expect(redisToggle).toHaveAttribute("aria-checked", "false");
    await redisToggle.click();
    await expect(redisToggle).toHaveAttribute("aria-checked", "true");

    // Delete button opens confirmation AlertDialog -> Confirm deletes project cleanly back to empty state
    await page.getByTestId("project-delete-btn").click();
    const deleteDialog = page.getByTestId("delete-project-confirm-dialog");
    await expect(deleteDialog).toBeVisible();
    await expect(deleteDialog).toContainText("core-api");
    await page.getByTestId("delete-project-confirm-btn").click();
    await expect(page.getByTestId("workspace-empty-state")).toBeVisible();
  });

  test("4. Tool mode navigation (Workspace, VPS/SSH, Activity Log) hides Services/DB header tabs and records audit trail", async ({ page }) => {
    await page.getByTestId("add-project-btn").click();
    await page.getByTestId("new-project-name-input").fill("billing-core");
    await page.getByTestId("new-project-code-input").fill("BC");
    await page.getByTestId("create-project-submit-btn").click();

    await expect(page.getByTestId("active-project-name")).toHaveText("billing-core");
    await expect(page.getByTestId("project-pill-billing-core")).toContainText("BC");

    // Services and DB/DSN tabs are removed from top header
    await expect(page.getByTestId("tool-tab-services")).toHaveCount(0);
    await expect(page.getByTestId("tool-tab-dsn")).toHaveCount(0);

    await page.getByTestId("tool-tab-vps").click();
    await expect(page.getByTestId("project-vps-view")).toBeVisible();

    await page.getByTestId("tool-tab-logs").click();
    await expect(page.getByTestId("project-logs-view")).toBeVisible();

    const auditList = page.getByTestId("audit-log-list");
    await expect(auditList).toBeVisible();
    await expect(auditList).toContainText("project.create");
    await expect(auditList).toContainText("billing-core");

    // Search filter + sub-tab switch + clear
    await page.getByTestId("audit-log-search-input").fill("billing-core");
    await expect(auditList).toContainText("billing-core");
    await page.getByTestId("audit-log-search-input").fill("non-matching-query");
    await expect(auditList).toContainText("No audit entries match current filters.");
    await page.getByTestId("audit-log-search-input").fill("");

    await page.getByTestId("container-logs-tab").click();
    await expect(page.getByTestId("project-logs-view")).toContainText("Container Logs — billing-core");
    await page.getByTestId("audit-log-tab").click();
    await page.getByTestId("audit-log-clear-btn").click();
    await expect(auditList).toContainText("No activity recorded yet.");

    await page.getByTestId("tool-tab-workspace").click();
    await expect(page.getByTestId("project-info-card")).toBeVisible();
  });

  test("5. Global Search (Ctrl+K) switches projects, toggles Right Inspector, and closes on Esc", async ({ page }) => {
    await page.getByTestId("add-project-btn").click();
    await page.getByTestId("new-project-name-input").fill("alpha-core");
    await page.getByTestId("create-project-submit-btn").click();

    await page.getByTestId("add-project-btn").click();
    await page.getByTestId("new-project-name-input").fill("shop-api");
    await page.getByTestId("create-project-submit-btn").click();

    await page.getByTestId("project-pill-alpha-core").click();
    await expect(page.getByTestId("active-project-name")).toHaveText("alpha-core");

    await page.keyboard.press("Control+k");
    const modalInput = page.getByPlaceholder("Search projects, views, SSH, or actions... (Esc to close)");
    await expect(modalInput).toBeVisible();

    // Toggle Right Inspector via command palette
    await modalInput.fill("Toggle Right Inspector");
    await page.getByRole("button", { name: /Toggle Right Inspector/i }).click();
    await expect(page.getByText("Inspector & Monitor")).toBeVisible();

    // Switch to shop-api via Ctrl+K
    await page.keyboard.press("Control+k");
    await modalInput.fill("shop-api");
    await page.getByRole("button", { name: /shop-api/i }).first().click();
    await expect(page.getByTestId("active-project-name")).toHaveText("shop-api");

    // Esc closes dialog
    await page.keyboard.press("Control+k");
    await expect(modalInput).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(modalInput).not.toBeVisible();
  });

  test("6. Settings page opens via Ctrl+, and header button, supports Midnight Ice theme, fonts, engine, telemetry", async ({ page }) => {
    await page.keyboard.press("Control+,");

    const settingsView = page.getByTestId("settings-view");
    await expect(settingsView).toBeVisible();
    await expect(page.getByTestId("header-settings-title")).toBeVisible();
    await expect(page.locator("[data-sonner-toast]")).toHaveCount(0);

    // General Settings
    await expect(page.getByTestId("settings-general-card")).toBeVisible();
    await expect(page.getByTestId("autostart-toggle")).toBeVisible();
    await expect(page.getByTestId("run-in-background-toggle")).toBeVisible();
    await expect(page.getByTestId("tray-status-badge")).toContainText("Đang hoạt động");

    await page.getByTestId("autostart-toggle").click();

    // Appearance Tab with Midnight Ice (Baby Blue) theme
    await page.getByTestId("settings-tab-appearance").click();
    await expect(page.getByTestId("settings-appearance-card")).toBeVisible();
    await expect(page.getByTestId("theme-midnight-ice-option")).toContainText("Midnight Ice");
    await expect(page.getByTestId("theme-midnight-ice-option")).toContainText("Mặc định");

    // Font Size live controls
    const customFontSizeInput = page.getByTestId("custom-font-size-input");
    await customFontSizeInput.fill("16");
    expect(await page.evaluate(() => document.documentElement.style.fontSize)).toBe("16px");

    await page.getByTestId("increase-font-size-btn").click();
    expect(await page.evaluate(() => document.documentElement.style.fontSize)).toBe("17px");

    await page.getByTestId("decrease-font-size-btn").click();
    expect(await page.evaluate(() => document.documentElement.style.fontSize)).toBe("16px");

    const resetFontSizeBtn = page.getByTestId("reset-font-size-btn");
    await resetFontSizeBtn.click();
    expect(await page.evaluate(() => document.documentElement.style.fontSize)).toBe("");

    // Font Family Combobox
    const comboboxTrigger = page.getByTestId("font-combobox-trigger");
    await comboboxTrigger.click();
    const comboboxDropdown = page.getByTestId("font-combobox-dropdown");
    await expect(comboboxDropdown).toBeVisible();

    await page.getByTestId("default-font-fira").click();
    await expect(comboboxDropdown).not.toBeVisible();
    expect(await page.evaluate(() => document.documentElement.style.getPropertyValue("--app-font-family"))).toContain("Fira Code");

    // Engine Tab
    await page.getByTestId("settings-tab-engine").click();
    await expect(page.getByTestId("settings-engine-card")).toBeVisible();
    await expect(page.getByTestId("engine-auto")).toBeVisible();

    // Telemetry Tab
    await page.getByTestId("settings-tab-telemetry").click();
    await expect(page.getByTestId("settings-telemetry-card")).toBeVisible();

    // Return to Workspace via tool tab & re-open Settings via header button
    await page.getByTestId("tool-tab-workspace").click();
    await expect(settingsView).not.toBeVisible();

    await page.getByTestId("header-settings-btn").click();
    await expect(settingsView).toBeVisible();
  });

  test("7. Notification Bell Popover toggles, triggers test notification, and marks as read", async ({ page }) => {
    const notifications: any[] = [];
    await page.route("**/wails/runtime", async (route) => {
      const payload = route.request().postDataJSON() as { args?: { methodID?: number; args?: any[] } };
      const methodID = payload?.args?.methodID;
      if (methodID === 1494842467) {
        const [title, message, level, category] = payload?.args?.args || [];
        const created = {
          id: `notif-${notifications.length + 1}`,
          title: title || "Test Notification",
          message: message || "Test message",
          level: level || "info",
          category: category || "system",
          is_read: false,
          action_type: "",
          action_payload: "",
          created_at: new Date().toISOString(),
        };
        notifications.unshift(created);
        return route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(created) });
      }
      if (methodID === 749241674) {
        return route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(notifications) });
      }
      if (methodID === 1073380197) {
        const unread = notifications.filter((n) => !n.is_read).length;
        return route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(unread) });
      }
      if (methodID === 3926394830) {
        notifications.forEach((n) => { n.is_read = true; });
        return route.fulfill({ status: 200, contentType: "application/json", body: "null" });
      }
      return route.fulfill({ status: 200, contentType: "application/json", body: "null" });
    });

    const notifBtn = page.getByTestId("header-notification-btn");
    await expect(notifBtn).toBeVisible();
    await notifBtn.click();

    const popover = page.getByTestId("notification-popover");
    await expect(popover).toBeVisible();

    await page.getByTestId("notification-test-btn").click();
    await expect(page.getByTestId("notification-item").first()).toBeVisible();
    const badge = page.getByTestId("notification-unread-badge");
    await expect(badge).toBeVisible();

    await page.getByTestId("notification-mark-all-read-btn").click();
    await expect(badge).toHaveCount(0);

    await page.locator("header").click({ position: { x: 20, y: 20 } });
    await expect(popover).toHaveCount(0);
  });

  test("8. Notification Settings tab manages desktop push, sound, level filters and rejects ntfy.sh", async ({ page }) => {
    await page.keyboard.press("Control+,");
    await expect(page.getByTestId("settings-view")).toBeVisible();

    await page.getByTestId("settings-tab-notifications").click();
    await expect(page.getByTestId("notification-settings-tab")).toBeVisible();

    const desktopToggle = page.getByTestId("toggle-desktop-notifications");
    await desktopToggle.click();
    await expect(desktopToggle).toContainText("Bật Thông Báo");

    const soundToggle = page.getByTestId("toggle-sound-notifications");
    await expect(soundToggle).toBeDisabled();

    await desktopToggle.click();
    await expect(desktopToggle).toContainText("Đang Bật");
    await expect(soundToggle).toBeEnabled();

    const webhookInput = page.getByTestId("webhook-url-input");
    await webhookInput.fill("https://ntfy.sh/my-forbidden-topic");
    await page.getByTestId("save-webhook-btn").click();
    await expect(webhookInput).toHaveValue("");

    await page.getByTestId("send-test-notification-btn").click();
  });

  test("9. Collapsible Left Sidebar & Right Inspector toggles persist and respond to shortcuts", async ({ page }) => {
    const rail = page.getByTestId("project-rail");
    const collapseBtn = page.getByTestId("sidebar-collapse-btn");
    const openBtn = page.getByTestId("toggle-left-sidebar-btn");

    // When sidebar is open: only sidebar's own collapse button is rendered (zero duplicate header toggle)
    await expect.poll(async () => Math.round((await rail.boundingBox())?.width ?? -1)).toBe(240);
    await expect(collapseBtn).toBeVisible();
    await expect(openBtn).toHaveCount(0);

    // Close Left Sidebar via sidebar's collapse button -> header open button appears
    await collapseBtn.click();
    await expect.poll(async () => Math.round((await rail.boundingBox())?.width ?? -1)).toBe(0);
    await expect(openBtn).toBeVisible();

    // Closed state persists across reload
    await page.reload();
    await expect.poll(async () => Math.round((await rail.boundingBox())?.width ?? -1)).toBe(0);
    await expect(openBtn).toBeVisible();

    // Reopen Left Sidebar via Ctrl+B -> header open button disappears again
    await page.keyboard.press("Control+b");
    await expect.poll(async () => Math.round((await rail.boundingBox())?.width ?? -1)).toBe(240);
    await expect(openBtn).toHaveCount(0);

    // Close and reopen via header open button
    await collapseBtn.click();
    await expect.poll(async () => Math.round((await rail.boundingBox())?.width ?? -1)).toBe(0);
    await openBtn.click();
    await expect.poll(async () => Math.round((await rail.boundingBox())?.width ?? -1)).toBe(240);
    await expect(openBtn).toHaveCount(0);

    // Toggle Right Inspector via header button
    await page.getByTestId("toggle-right-sidebar-btn").click();
    await expect(page.getByText("Inspector & Monitor")).toBeVisible();
    await page.getByTestId("toggle-right-sidebar-btn").click();
    await expect(page.getByText("Inspector & Monitor")).toHaveCount(0);
  });

  test("10. Workspace pinning, filtering, and sorting (default: recently updated)", async ({ page }) => {
    // Seed 3 real projects sequentially (oldest -> newest): alpha-app, shop-api (running postgres), web-ui (idle)
    await page.getByTestId("add-project-btn").click();
    await page.getByTestId("new-project-name-input").fill("alpha-app");
    await page.getByTestId("project-link-svc-global-postgres").click();
    await page.getByTestId("create-project-submit-btn").click();

    await page.getByTestId("add-project-btn").click();
    await page.getByTestId("new-project-name-input").fill("shop-api");
    await page.getByTestId("project-link-svc-global-mysql").click();
    await page.getByTestId("create-project-submit-btn").click();

    await page.getByTestId("add-project-btn").click();
    await page.getByTestId("new-project-name-input").fill("web-ui");
    await page.getByTestId("create-project-submit-btn").click();

    const workspaceRows = page.locator('[data-testid="workspace-list"] > [data-testid^="project-row-"]');

    // Default sort is "Recently updated": web-ui -> shop-api -> alpha-app
    await expect(workspaceRows).toHaveCount(3);
    await expect(workspaceRows.nth(0)).toHaveAttribute("data-testid", "project-row-web-ui");
    await expect(workspaceRows.nth(1)).toHaveAttribute("data-testid", "project-row-shop-api");
    await expect(workspaceRows.nth(2)).toHaveAttribute("data-testid", "project-row-alpha-app");

    // Pin alpha-app -> moves to top and persists across reload
    await page.getByTestId("project-row-alpha-app").hover();
    await page.getByTestId("pin-project-alpha-app").click();
    await expect(workspaceRows.nth(0)).toHaveAttribute("data-testid", "project-row-alpha-app");

    await page.reload();
    await expect(workspaceRows.nth(0)).toHaveAttribute("data-testid", "project-row-alpha-app");

    // Filter by Pinned -> only alpha-app shown
    await page.getByTestId("workspace-filter-btn").click();
    await expect(page.getByTestId("workspace-filter-popover")).toBeVisible();
    await page.getByTestId("workspace-filter-pinned").click();
    await expect(workspaceRows).toHaveCount(1);
    await expect(workspaceRows.nth(0)).toHaveAttribute("data-testid", "project-row-alpha-app");

    // Filter by Running -> web-ui (no linked running services) hidden; alpha-app & shop-api shown
    await page.getByTestId("workspace-filter-running").click();
    await expect(workspaceRows).toHaveCount(2);
    await expect(page.getByTestId("project-row-web-ui")).toHaveCount(0);

    // Reset back to All, close popover, & unpin alpha-app
    await page.getByTestId("workspace-filter-all").click();
    await expect(workspaceRows).toHaveCount(3);
    await page.keyboard.press("Escape");
    await expect(page.getByTestId("workspace-filter-popover")).toHaveCount(0);
    await page.getByTestId("pin-project-alpha-app").click();

    // Sort by Name (Z -> A): web-ui -> shop-api -> alpha-app
    await page.getByTestId("workspace-filter-btn").click();
    await expect(page.getByTestId("workspace-filter-popover")).toBeVisible();
    await page.getByTestId("workspace-sort-name-desc").click();
    await expect(workspaceRows.nth(0)).toHaveAttribute("data-testid", "project-row-web-ui");
    await expect(workspaceRows.nth(1)).toHaveAttribute("data-testid", "project-row-shop-api");
    await expect(workspaceRows.nth(2)).toHaveAttribute("data-testid", "project-row-alpha-app");

    // Switch back to Recently updated, mutate alpha-app by linking Redis -> alpha-app moves to top
    await page.getByTestId("workspace-sort-recent").click();
    await page.keyboard.press("Escape");
    await page.getByTestId("project-pill-alpha-app").click();
    await page.getByTestId("link-service-btn-global-redis").click();
    await expect(workspaceRows.nth(0)).toHaveAttribute("data-testid", "project-row-alpha-app");
  });

  test("11. Resizable sidebar respects max/min width, clean 2-group Projects/Services layout, and bottom bar build metadata", async ({ page }) => {
    const rail = page.getByTestId("project-rail");
    const handle = page.getByTestId("sidebar-resize-handle");

    // Clean 2-group sidebar: Projects + Services, zero removed footer buttons
    await expect(page.getByTestId("sidebar-projects-group")).toBeVisible();
    await expect(page.getByTestId("sidebar-services-group")).toBeVisible();
    await expect(page.getByTestId("rail-search-btn")).toHaveCount(0);
    await expect(page.getByTestId("rail-settings-btn")).toHaveCount(0);

    // Services group contains Database (PostgreSQL, MySQL, Redis, Valkey), Observability (OTEL, Grafana, VictoriaMetrics, VictoriaLogs, Vector, vmagent), and standalone services
    const servicesGroup = page.getByTestId("sidebar-services-group");
    const obsSubgroup = page.getByTestId("sidebar-service-category-observability");
    await expect(obsSubgroup).toBeVisible();
    for (const label of [
      "PostgreSQL",
      "MySQL",
      "Redis",
      "Valkey",
      "Observability",
      "OTEL",
      "Grafana",
      "VictoriaMetrics",
      "VictoriaLogs",
      "Vector",
      "vmagent",
      "Payment",
      "VietQR",
      "RustFS",
      "Meilisearch",
      "Sockudo",
    ]) {
      await expect(servicesGroup).toContainText(label);
    }

    // Toggle Meilisearch in sidebar and verify persistence across reload
    const meiliToggle = page.getByTestId("global-service-toggle-global-meilisearch");
    await expect(servicesGroup).toContainText("3/14");
    await meiliToggle.click();
    await expect(servicesGroup).toContainText("4/14");
    await page.reload();
    await expect(page.getByTestId("sidebar-services-group")).toContainText("4/14");

    // Drag resize handle right past max width -> clamps strictly to 360px
    const handleBox = await handle.boundingBox();
    expect(handleBox).not.toBeNull();
    const hy = handleBox!.y + handleBox!.height / 2;
    await page.mouse.move(handleBox!.x + handleBox!.width / 2, hy);
    await page.mouse.down();
    await page.mouse.move(500, hy, { steps: 5 });
    await page.mouse.up();
    await expect.poll(async () => Math.round((await rail.boundingBox())?.width ?? -1)).toBe(360);

    // Drag resize handle left past min width -> clamps strictly to 200px
    const handleBoxMax = await handle.boundingBox();
    expect(handleBoxMax).not.toBeNull();
    await page.mouse.move(handleBoxMax!.x + handleBoxMax!.width / 2, hy);
    await page.mouse.down();
    await page.mouse.move(120, hy, { steps: 5 });
    await page.mouse.up();
    await expect.poll(async () => Math.round((await rail.boundingBox())?.width ?? -1)).toBe(200);

    // Double-click resize handle -> resets to 240px
    await handle.dblclick();
    await expect.poll(async () => Math.round((await rail.boundingBox())?.width ?? -1)).toBe(240);

    // Bottom status bar displays version, build date, and hash
    const buildInfo = page.getByTestId("status-bar-build-info");
    await expect(buildInfo).toBeVisible();
    await expect(buildInfo).toContainText(/v\d+\.\d+\.\d+.*20\d{2}\.\d{2}\.\d{2}/);
  });

  test("12. Bottom bar shows hardware specs with detailed device dropdown and omits shortcut hints", async ({ page }) => {
    await page.route("**/wails/runtime", async (route) => {
      const payload = route.request().postDataJSON() as { args?: { methodID?: number } };
      const methodID = payload?.args?.methodID;
      if (methodID === 3867802874) {
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            os: "linux",
            arch: "amd64",
            hostname: "dev-workstation",
            num_cpu: 16,
            go_version: "1.27.3",
            memory_alloc_mb: 48,
            memory_total_mb: 128,
          }),
        });
      }
      if (methodID === 3183772655) {
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            selected_engine: "auto",
            active_engine: "podman",
            docker_found: false,
            docker_version: "",
            podman_found: true,
            podman_version: "5.4.1",
          }),
        });
      }
      return route.fulfill({ status: 200, contentType: "application/json", body: "null" });
    });

    await page.goto("/");

    const statusBar = page.getByTestId("workspace-status-bar");
    await expect(statusBar).toBeVisible();
    await expect(statusBar).not.toContainText("Ctrl+B Sidebar");
    await expect(statusBar).not.toContainText("Ctrl+K Search");

    const trigger = page.getByTestId("status-bar-system-trigger");
    await expect(trigger).toContainText("16 Cores");
    await expect(trigger).toContainText("48 / 128 MB");

    // Click to open detailed device status dropdown
    await trigger.click();
    const popover = page.getByTestId("status-bar-system-popover");
    await expect(popover).toBeVisible();
    await expect(popover).toContainText("Device & Runtime Status");
    await expect(popover).toContainText("dev-workstation");
    await expect(popover).toContainText("linux (amd64)");
    await expect(popover).toContainText("Podman (5.4.1)");
    await expect(popover).toContainText("SQLite WAL");
    await expect(popover).toContainText("v1.27.3");

    // Open Inspector from dropdown footer
    await page.getByTestId("status-bar-open-inspector").click();
    await expect(popover).toHaveCount(0);
    await expect(page.getByText("Inspector & Monitor")).toBeVisible();
  });

  test("13. Option 2 Service Workspace: Web UI iframe, sidebar gear Config editor, DB overview, and bottom Logs/Shell drawer", async ({ page }) => {
    // 1. Click RustFS row -> opens Option 2 IDE Service Workspace with embedded Web UI & bottom Logs drawer
    await page.getByTestId("global-service-row-global-rustfs").locator("button").first().click();
    await expect(page.getByTestId("service-detail-header")).toContainText("RustFS");
    const iframe = page.getByTestId("service-webui-iframe");
    await expect(iframe).toBeVisible();
    await expect(iframe).toHaveAttribute("src", "http://127.0.0.1:9001/rustfs/console/");

    // Toggle Web UI Fullscreen on -> covers full viewport -> Exit with Esc
    const webUiContainer = page.getByTestId("service-webui-container");
    const initialBox = await webUiContainer.boundingBox();
    const fullscreenBtn = page.getByTestId("service-webui-fullscreen-btn");
    await fullscreenBtn.click();
    await expect(fullscreenBtn).toContainText("Exit");
    const viewport = page.viewportSize()!;
    await expect.poll(async () => Math.round((await webUiContainer.boundingBox())?.width ?? 0)).toBe(viewport.width);
    await expect.poll(async () => Math.round((await webUiContainer.boundingBox())?.height ?? 0)).toBe(viewport.height);
    await page.keyboard.press("Escape");
    await expect(fullscreenBtn).toContainText("Fullscreen");
    await expect.poll(async () => Math.round((await webUiContainer.boundingBox())?.width ?? 0)).toBe(Math.round(initialBox!.width));
    await expect(page.getByTestId("service-bottom-drawer")).toContainText("Logs (devtool-rustfs)");

    // Switch bottom drawer to Container Shell, run `status`, then collapse & expand
    await page.getByTestId("service-drawer-tab-shell").click();
    const shellInput = page.getByTestId("service-shell-input");
    await shellInput.fill("status");
    await shellInput.press("Enter");
    await expect(page.getByTestId("service-bottom-drawer")).toContainText("container=devtool-rustfs");

    await page.getByTestId("service-drawer-toggle-btn").click();
    await expect(shellInput).toHaveCount(0);
    await page.getByTestId("service-drawer-toggle-btn").click();
    await expect(shellInput).toBeVisible();

    // 2. Click sidebar gear icon on Meilisearch -> opens Config tab directly
    await page.getByTestId("global-service-row-global-meilisearch").hover();
    await page.getByTestId("global-service-config-global-meilisearch").click();
    await expect(page.getByTestId("service-config-panel")).toBeVisible();

    // Change host port 7700 -> 7701, add env var, and Save & Recreate
    await page.getByTestId("service-config-port-host-0").fill("7701");
    await page.getByTestId("service-config-add-env").click();
    await page.getByTestId("service-config-env-key-2").fill("MEILI_NO_ANALYTICS");
    await page.getByTestId("service-config-env-val-2").fill("true");
    await page.getByTestId("service-config-save-btn").click();

    await expect(page.getByTestId("global-service-row-global-meilisearch")).toContainText(":7701");

    // Verify persistence across reload
    await page.reload();
    await expect(page.getByTestId("global-service-row-global-meilisearch")).toContainText(":7701");

    // 3. Click PostgreSQL -> opens DB Overview with v18 image & masked DSN + Reveal, then switch back to devtool project
    await page.getByTestId("global-service-row-global-postgres").locator("button").first().click();
    await expect(page.getByTestId("service-detail-header")).toContainText("postgres:18-alpine");
    const dsnCard = page.getByTestId("service-db-dsn-card");
    await expect(dsnCard).toBeVisible();
    await expect(dsnCard).toContainText("••••••••");
    await page.getByTestId("service-db-reveal-dsn").click();
    await expect(dsnCard).toContainText("devtool_local");

    await page.getByTestId("tool-tab-workspace").click();
    await expect(page.getByTestId("workspace-empty-state")).toBeVisible();
  });

  test("14. Live managed service backend hydration, proxy Web UI iframe, real logs, and container shell exec", async ({ page }) => {
    await page.addInitScript(() => {
      (window as { _wails?: { environment?: { OS?: string } } })._wails = {
        environment: { OS: "linux" },
      };
    });

    const openedExternalUrls: string[] = [];
    let meiliRunning = false;
    const baseStates = () => [
      {
        config: {
          id: "global-postgres",
          name: "PostgreSQL",
          category: "database",
          version: "17.2",
          description: "Relational SQL database",
          container_name: "devtool-postgres",
          image: "postgres:17.2-alpine",
          network: "devtool-net",
          has_web_ui: false,
          dsn_template: "postgres://devtool:devtool_local@127.0.0.1:5432/devtool?sslmode=disable",
          cli_command: "psql postgres://devtool:devtool_local@127.0.0.1:5432/devtool",
          ports: [{ id: "pg-main", label: "SQL Port", host_ip: "127.0.0.1", host_port: 5432, container_port: 5432, protocol: "tcp" }],
          env_vars: [{ id: "pg-e1", key: "POSTGRES_USER", value: "devtool" }],
          volume_host_path: "~/.devtool/volumes/postgres",
          volume_container_path: "/var/lib/postgresql/data",
          memory_limit_mb: 512,
          restart_policy: "unless-stopped",
          auto_start: false,
        },
        engine: "podman",
        running: true,
        status: "running",
        uptime: "12m",
        endpoint: ":5432",
      },
      {
        config: {
          id: "global-meilisearch",
          name: "Meilisearch",
          category: "search",
          version: "1.12",
          description: "Full-text local search engine",
          container_name: "devtool-meilisearch",
          image: "getmeili/meilisearch:v1.12",
          network: "devtool-net",
          has_web_ui: true,
          web_ui_label: "Meilisearch Dashboard",
          ports: [{ id: "meili-http", label: "HTTP / Web UI", host_ip: "127.0.0.1", host_port: 7700, container_port: 7700, protocol: "tcp" }],
          env_vars: [{ id: "meili-e1", key: "MEILI_MASTER_KEY", value: "devtool_meili_master_key", secret: true }],
          volume_host_path: "~/.devtool/volumes/meilisearch",
          volume_container_path: "/meili_data",
          memory_limit_mb: 512,
          restart_policy: "unless-stopped",
          auto_start: false,
        },
        engine: "podman",
        running: meiliRunning,
        status: meiliRunning ? "running" : "stopped",
        uptime: meiliRunning ? "just now" : "stopped",
        endpoint: ":7700",
        web_ui_url: "http://127.0.0.1:7700",
        proxy_web_ui_url: "http://127.0.0.1:45123",
      },
    ];

    await page.route("**/wails/runtime", async (route) => {
      const payload = route.request().postDataJSON() as {
        object?: number;
        method?: number;
        args?: { methodID?: number; url?: string; args?: unknown[] };
      };
      if (payload?.object === 9 && payload?.method === 0) {
        if (typeof payload.args?.url === "string") {
          openedExternalUrls.push(payload.args.url);
        }
        return route.fulfill({ status: 200, contentType: "application/json", body: "null" });
      }
      const methodID = payload?.args?.methodID;

      if (methodID === 3504107039) {
        return route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(baseStates()) });
      }
      if (methodID === 1189940434) {
        meiliRunning = true;
        const meiliState = baseStates().find((s) => s.config.id === "global-meilisearch");
        return route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(meiliState) });
      }
      if (methodID === 3228329653) {
        const argID = String(payload?.args?.args?.[0] ?? "");
        openedExternalUrls.push(`reset:${argID}`);
        meiliRunning = true;
        const meiliState = baseStates().find((s) => s.config.id === "global-meilisearch");
        return route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(meiliState) });
      }
      if (methodID === 3162614205) {
        const logLines = Array.from({ length: 29 }, (_, idx) => ({
          timestamp: `20:25:${String(idx).padStart(2, "0")}`,
          level: "INFO",
          message: `Meilisearch bootstrap step #${idx + 1}`,
        }));
        logLines.push({
          timestamp: "20:25:59",
          level: "INFO",
          message: "Meilisearch listening on 0.0.0.0:7700 (live container)",
        });
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify(logLines),
        });
      }
      if (methodID === 2704796100) {
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            stdout: "meilisearch 1.12.0 (podman exec)",
            stderr: "",
            exit_code: 0,
            duration_ms: 9,
          }),
        });
      }
      if (methodID === 3183772655) {
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            selected_engine: "auto",
            active_engine: "podman",
            docker_found: true,
            docker_version: "29.7.2",
            podman_found: true,
            podman_version: "5.7.0",
          }),
        });
      }
      return route.fulfill({ status: 200, contentType: "application/json", body: "null" });
    });

    await page.goto("/");

    // Open Meilisearch -> starts stopped -> click Start -> invokes StartManagedService -> embeds proxy_web_ui_url
    await page.getByTestId("global-service-row-global-meilisearch").locator("button").first().click();
    await expect(page.getByTestId("service-start-from-empty-btn")).toBeVisible();
    await page.getByTestId("service-start-from-empty-btn").click();

    await expect(page.getByTestId("service-engine-badge")).toContainText("podman");
    await expect(page.getByTestId("header-service-name")).toContainText("Meilisearch");
    const iframe = page.getByTestId("service-webui-iframe");
    await expect(iframe).toBeAttached();
    await expect(iframe).toHaveAttribute("src", "http://127.0.0.1:45123");

    // Verify Open button invokes Wails Browser.OpenURL in native WebView mode
    await page.getByTestId("service-detail-open-external-btn").click();
    await expect.poll(() => openedExternalUrls[0] ?? "").toBe("http://127.0.0.1:7700/");

    // Verify real logs fetched via GetManagedServiceLogs and Follow auto-scrolls to bottom
    await expect(page.getByTestId("service-bottom-drawer")).toContainText("live container");
    const logsStream = page.getByTestId("service-logs-stream");
    await expect.poll(async () => {
      return logsStream.evaluate((el) => el.scrollHeight > el.clientHeight && el.scrollTop + el.clientHeight >= el.scrollHeight - 2);
    }).toBe(true);

    // Disable Follow -> scroll manually to top -> stays at top -> re-enable Follow -> snaps back to bottom
    await page.getByTestId("service-logs-follow-switch").click();
    await logsStream.evaluate((el) => {
      el.scrollTop = 0;
    });
    expect(await logsStream.evaluate((el) => el.scrollTop)).toBe(0);
    await page.getByTestId("service-logs-follow-switch").click();
    await expect.poll(async () => {
      return logsStream.evaluate((el) => el.scrollTop + el.clientHeight >= el.scrollHeight - 2);
    }).toBe(true);

    // Verify Container Shell invokes ExecManagedServiceCommand
    await page.getByTestId("service-drawer-tab-shell").click();
    const shellInput = page.getByTestId("service-shell-input");
    await shellInput.fill("meilisearch --version");
    await shellInput.press("Enter");
    await expect(page.getByTestId("service-bottom-drawer")).toContainText("meilisearch 1.12.0 (podman exec)");

    // Verify Reset Service confirmation modal & RPC invocation
    await page.getByTestId("service-detail-reset-btn").click();
    const resetDialog = page.getByTestId("service-reset-confirm-dialog");
    await expect(resetDialog).toBeVisible();
    await expect(resetDialog).toContainText("devtool-meilisearch");
    await page.getByTestId("service-reset-confirm-btn").click();
    await expect(resetDialog).toBeHidden();
    await expect.poll(() => openedExternalUrls.includes("reset:global-meilisearch")).toBe(true);
  });

  test("15. Sockudo Realtime Control Deck: Multi-App CRUD, live stats, active channels, and HTTP event trigger", async ({ page }) => {
    const sockudoTriggered: Array<{ app_id?: string; channel: string; event: string }> = [];
    let sockudoApps = [
      {
        id: "app-id",
        name: "Default App",
        key: "app-key",
        secret: "app-secret",
        enabled: true,
        max_connections: 100000,
        max_client_events_per_second: 1000,
        enable_client_messages: true,
        enable_user_authentication: true,
        allowed_origins: ["*"],
      },
    ];

    await page.route("**/wails/runtime", async (route) => {
      const payload = route.request().postDataJSON() as {
        args?: { methodID?: number; args?: unknown[] };
      };
      const methodID = payload?.args?.methodID;

      if (methodID === 3504107039) {
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify([
            {
              config: {
                id: "global-sockudo",
                name: "Sockudo",
                category: "realtime",
                version: "latest",
                description: "Pusher-compatible real-time WebSocket server",
                container_name: "devtool-sockudo",
                image: "sockudo/sockudo:latest",
                network: "devtool-net",
                has_web_ui: false,
                dsn_template: "ws://127.0.0.1:6001/app/app-key?protocol=7&client=js&version=8.4.0",
                cli_command: "curl -i http://127.0.0.1:6001/up",
                ports: [
                  { id: "sk-ws", label: "WebSocket / API", host_ip: "127.0.0.1", host_port: 6001, container_port: 6001, protocol: "tcp" },
                  { id: "sk-metrics", label: "Metrics / Health", host_ip: "127.0.0.1", host_port: 9601, container_port: 9601, protocol: "tcp" },
                ],
                env_vars: [
                  { id: "sk-e1", key: "SOCKUDO_DEFAULT_APP_ID", value: "app-id" },
                  { id: "sk-e2", key: "SOCKUDO_DEFAULT_APP_KEY", value: "app-key" },
                ],
                volume_host_path: "~/.devtool/volumes/sockudo/config",
                volume_container_path: "/app/config",
                memory_limit_mb: 256,
                restart_policy: "unless-stopped",
                auto_start: false,
              },
              engine: "podman",
              running: true,
              status: "running",
              uptime: "5m",
              endpoint: ":6001",
            },
          ]),
        });
      }
      if (methodID === 1031327024) {
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify(sockudoApps),
        });
      }
      if (methodID === 3980136811) {
        const arg0 = payload?.args?.args?.[0] as (typeof sockudoApps)[number];
        sockudoApps = [...sockudoApps, arg0];
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify(arg0),
        });
      }
      if (methodID === 2164450466) {
        const arg0 = payload?.args?.args?.[0] as (typeof sockudoApps)[number];
        sockudoApps = sockudoApps.map((a) => (a.id === arg0.id ? arg0 : a));
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify(arg0),
        });
      }
      if (methodID === 1700972392) {
        const arg0 = String(payload?.args?.args?.[0] ?? "");
        sockudoApps = sockudoApps.filter((a) => a.id !== arg0);
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: "null",
        });
      }
      if (methodID === 3027723244) {
        const reqAppID = String(payload?.args?.args?.[0] ?? "");
        const selected = sockudoApps.find((a) => a.id === reqAppID) ?? sockudoApps[0];
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            healthy: true,
            health_message: "OK",
            app_id: selected.id,
            app_key: selected.key,
            apps: sockudoApps,
            http_url: "http://127.0.0.1:6001",
            ws_url: `ws://127.0.0.1:6001/app/${selected.key}?protocol=7&client=devtool&version=1.0.0`,
            metrics_url: "http://127.0.0.1:9601/metrics",
            active_connections: 7,
            total_messages: 42,
            total_http_requests: 9,
            memory_mb: 21.5,
            channels: [
              { name: "orders.live", occupied: true, subscription_count: 5 },
              { name: "presence-lobby", occupied: true, subscription_count: 2, user_count: 2 },
            ],
            metrics: [{ name: "sockudo_connected", value: 7, labels: `app="${selected.id}"` }],
            fetched_at: "21:15:00",
          }),
        });
      }
      if (methodID === 3855286428) {
        const arg0 = (payload?.args?.args?.[0] ?? {}) as { app_id?: string; channel?: string; event?: string };
        if (arg0.channel && arg0.event) {
          sockudoTriggered.push({ app_id: arg0.app_id, channel: arg0.channel, event: arg0.event });
        }
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            status_code: 200,
            response_body: "{}",
            duration_ms: 4,
          }),
        });
      }
      if (methodID === 3162614205) {
        return route.fulfill({ status: 200, contentType: "application/json", body: "[]" });
      }
      return route.fulfill({ status: 200, contentType: "application/json", body: "null" });
    });

    await page.goto("/");

    await page.getByTestId("global-service-row-global-sockudo").locator("button").first().click();
    const deck = page.getByTestId("sockudo-control-deck");
    await expect(deck).toBeVisible();
    await expect(deck).toContainText("Healthy • OK");
    await expect(page.getByTestId("sockudo-apps-card")).toBeVisible();
    await expect(page.getByTestId("sockudo-app-row-app-id")).toBeVisible();
    await expect(page.getByTestId("sockudo-stat-connections")).toContainText("7");
    await expect(page.getByTestId("sockudo-stat-channels")).toContainText("2");

    // Create a second Sockudo app via modal dialog
    await page.getByTestId("sockudo-new-app-btn").click();
    await expect(page.getByTestId("sockudo-app-dialog")).toBeVisible();
    await page.getByTestId("sockudo-app-name-input").fill("Shop Realtime");
    await page.getByTestId("sockudo-app-id-input").fill("shop-rt");
    await page.getByTestId("sockudo-app-key-input").fill("shop-key-01");
    await page.getByTestId("sockudo-app-secret-input").fill("shop-secret-01");
    await page.getByTestId("sockudo-app-save-btn").click();

    await expect(page.getByTestId("sockudo-app-row-shop-rt")).toBeVisible();
    await expect(page.getByTestId("sockudo-app-row-shop-rt")).toContainText("Shop Realtime");

    // Edit the new app's display name
    await page.getByTestId("sockudo-app-edit-shop-rt").click();
    await expect(page.getByTestId("sockudo-app-dialog")).toBeVisible();
    await page.getByTestId("sockudo-app-name-input").fill("Shop Realtime V2");
    await page.getByTestId("sockudo-app-save-btn").click();
    await expect(page.getByTestId("sockudo-app-row-shop-rt")).toContainText("Shop Realtime V2");

    // Click orders.live channel -> fills Event Tester channel -> send event under active shop-rt -> shows 200 OK
    await page.getByTestId("sockudo-channel-orders.live").click();
    await expect(page.getByTestId("sockudo-trigger-channel")).toHaveValue("orders.live");
    await page.getByTestId("sockudo-trigger-event").fill("order.paid");
    await page.getByTestId("sockudo-trigger-btn").click();

    await expect(page.getByTestId("sockudo-trigger-status")).toContainText("200 OK");
    expect(sockudoTriggered).toEqual([{ app_id: "shop-rt", channel: "orders.live", event: "order.paid" }]);

    // Delete shop-rt -> falls back cleanly to app-id
    await page.getByTestId("sockudo-app-delete-shop-rt").click();
    await expect(page.getByTestId("sockudo-app-row-shop-rt")).toHaveCount(0);
    await expect(page.getByTestId("sockudo-app-row-app-id")).toContainText("Active");
  });

  test("16. Databases Group & Studio: multi-driver SSH connection, schema explorer, records browser, SQL console, export & import", async ({ page }) => {
    let dbConnections: Array<Record<string, unknown>> = [];
    let sshHostTrusted = false;

    await page.route("**/wails/runtime", async (route) => {
      const payload = route.request().postDataJSON() as {
        args?: { methodID?: number; args?: unknown[] };
      };
      const methodID = payload?.args?.methodID;

      if (methodID === 276908968) {
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify(dbConnections),
        });
      }
      if (methodID === 3945000447) {
        const arg0 = (payload?.args?.args?.[0] ?? {}) as { ssh_enabled?: boolean };
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            connected: true,
            server_version: "PostgreSQL 18.1 on x86_64-linux",
            latency_ms: 11,
            tunnel_active: Boolean(arg0.ssh_enabled),
            message: "Connection verified",
            logs: [
              "[+0ms] [ssh] Dialing bastion.prod.io:22...",
              "[+42ms] [db] Ping succeeded (PostgreSQL 18.1)",
            ],
          }),
        });
      }
      if (methodID === 2499116897) {
        if (!sshHostTrusted) {
          return route.fulfill({
            status: 200,
            contentType: "application/json",
            body: JSON.stringify({
              connected: false,
              server_version: "",
              latency_ms: 9,
              tunnel_active: false,
              message: "SSH tunnel failed: ssh handshake with bastion.prod.io:22: ssh: handshake failed: knownhosts: key is unknown",
              logs: [
                "[+0ms] [ssh] Opening tunnel via ubuntu@bastion.prod.io:22 -> 10.0.0.15:5432",
                "[+9ms] [ssh] Unknown host key for [bastion.prod.io]:22 (ssh-ed25519 SHA256:testfingerprint123) — not found in ~/.ssh/known_hosts",
              ],
              host_key_prompt: {
                host: "[bastion.prod.io]:22",
                key_type: "ssh-ed25519",
                fingerprint: "SHA256:testfingerprint123",
                public_key: "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAITest",
                known_hosts_path: "~/.ssh/known_hosts",
                mismatch: false,
              },
            }),
          });
        }
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            connected: true,
            server_version: "SSH-2.0-OpenSSH_9.6p1",
            latency_ms: 8,
            tunnel_active: true,
            message: "SSH connected to ubuntu@bastion.prod.io:22",
            logs: [
              "[+0ms] [ssh] Opening tunnel via ubuntu@bastion.prod.io:22 -> 10.0.0.15:5432",
              "[+8ms] [ssh] SSH authentication succeeded (DB target not tested — use Test Connection to verify DB)",
            ],
          }),
        });
      }
      if (methodID === 2177744659) {
        sshHostTrusted = true;
        return route.fulfill({ status: 200, contentType: "application/json", body: "null" });
      }
      if (methodID === 2245683478) {
        const arg0 = (payload?.args?.args?.[0] ?? {}) as Record<string, unknown>;
        const saved = { ...arg0, id: (arg0.id as string) || "db-prod-pg" };
        dbConnections = [saved];
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify(saved),
        });
      }
      if (methodID === 1560286776) {
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify(["app_prod", "analytics"]),
        });
      }
      if (methodID === 2850161179) {
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify([
            { schema: "public", name: "users", type: "TABLE", row_estimate: 42 },
            { schema: "public", name: "orders", type: "TABLE", row_estimate: 120 },
          ]),
        });
      }
      if (methodID === 3535749525) {
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            database: "app_prod",
            schema: "public",
            table: "users",
            columns: [
              { name: "id", data_type: "bigint", nullable: false, default_value: "", is_primary_key: true },
              { name: "email", data_type: "text", nullable: false, default_value: "", is_primary_key: false },
            ],
            indexes: [{ name: "users_pkey", columns: ["id"], unique: true, primary: true }],
            ddl: 'CREATE TABLE "public"."users" (\n  "id" bigint NOT NULL,\n  "email" text NOT NULL,\n  PRIMARY KEY ("id")\n);',
          }),
        });
      }
      if (methodID === 952767212) {
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            columns: ["id", "email"],
            rows: [
              [1, "alice@prod.io"],
              [2, "bob@prod.io"],
            ],
            total_rows: 2,
            rows_affected: 0,
            duration_ms: 5,
            truncated: false,
            is_result_set: true,
            message: "2 rows of 2",
          }),
        });
      }
      if (methodID === 4292989999) {
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            columns: ["id", "email"],
            rows: [[1, "alice@prod.io"]],
            total_rows: 1,
            rows_affected: 0,
            duration_ms: 3,
            truncated: false,
            is_result_set: true,
            message: "1 row(s) returned in 3ms",
          }),
        });
      }
      if (methodID === 1990554757) {
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            format: "sql",
            file_name: "app_prod_dump.sql",
            content: "CREATE TABLE users (id INT);\nINSERT INTO users VALUES (1);",
            bytes_written: 62,
            tables_count: 1,
            rows_count: 1,
            duration_ms: 6,
          }),
        });
      }
      if (methodID === 472789810) {
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            statements_executed: 2,
            rows_affected: 2,
            duration_ms: 8,
            message: "Imported 2 statements (2 rows affected) in 8ms",
          }),
        });
      }
      return route.fulfill({ status: 200, contentType: "application/json", body: "null" });
    });

    await page.goto("/");

    // 1. Sidebar has Databases group -> open Add Database dialog -> enable SSH -> Test -> Save
    await expect(page.getByTestId("sidebar-databases-group")).toBeVisible();
    await page.getByTestId("sidebar-add-database-btn").click();
    await expect(page.getByTestId("db-connection-dialog")).toBeVisible();

    const driverTrigger = page.getByTestId("db-conn-driver-select");
    const driverTriggerInfo = await driverTrigger.evaluate((el) => {
      const cs = getComputedStyle(el);
      return {
        tagName: el.tagName,
        slot: el.getAttribute("data-slot"),
        backgroundColor: cs.backgroundColor,
        color: cs.color,
      };
    });
    expect(driverTriggerInfo.tagName).not.toBe("SELECT");
    expect(driverTriggerInfo.slot).toBe("select-trigger");
    expect(driverTriggerInfo.backgroundColor).toBe("rgb(6, 10, 20)");
    expect(driverTriggerInfo.color).toBe("rgb(248, 250, 252)");

    // Verify custom Midnight Ice dropdown opens above the modal cleanly without OS native popup
    await driverTrigger.click();
    const driverMenu = page.locator('[data-slot="select-content"]');
    await expect(driverMenu).toBeVisible();
    const driverMenuBg = await driverMenu.evaluate((el) => getComputedStyle(el).backgroundColor);
    expect(driverMenuBg).toBe("rgb(11, 17, 32)");
    await driverMenu.getByRole("option", { name: "PostgreSQL" }).click();
    await expect(driverMenu).toBeHidden();

    await page.getByTestId("db-conn-name-input").fill("Prod SSH PG");
    await page.getByTestId("db-conn-host-input").fill("10.0.0.15");
    await page.getByTestId("db-conn-database-input").fill("app_prod");

    // Verify PasswordInput show/hide toggle behavior
    const dbPasswordInput = page.getByTestId("db-conn-password-input");
    const dbPasswordToggle = dbPasswordInput.locator("..").locator('[data-slot="password-toggle"]');
    await expect(dbPasswordInput).toHaveAttribute("type", "password");
    await dbPasswordToggle.click();
    await expect(dbPasswordInput).toHaveAttribute("type", "text");
    await dbPasswordToggle.click();
    await expect(dbPasswordInput).toHaveAttribute("type", "password");

    await page.getByTestId("db-conn-ssh-switch").click();
    await page.getByTestId("db-conn-ssh-host-input").fill("bastion.prod.io");
    await page.getByTestId("db-conn-ssh-user-input").fill("ubuntu");

    // Verify dedicated Test SSH Tunnel button detects unknown known_hosts key -> offers Trust prompt -> retests cleanly
    await page.getByTestId("db-test-ssh-btn").click();
    await expect(page.getByTestId("db-ssh-hostkey-prompt")).toBeVisible();
    await expect(page.getByTestId("db-ssh-hostkey-prompt")).toContainText("SHA256:testfingerprint123");
    await page.getByTestId("db-trust-hostkey-btn").click();
    await expect(page.getByTestId("db-ssh-test-result")).toContainText("SSH Connected");
    await expect(page.getByTestId("db-ssh-test-result")).toContainText("SSH-2.0-OpenSSH_9.6p1");
    await expect(page.getByTestId("db-ssh-test-logs")).toBeVisible();

    await page.getByTestId("db-test-connection-btn").click();
    await expect(page.getByTestId("db-test-result")).toContainText("PostgreSQL 18.1");
    await expect(page.getByTestId("db-test-result")).toContainText("SSH Tunnel");
    await expect(page.getByTestId("db-test-logs")).toBeVisible();
    await expect(page.getByTestId("db-test-logs")).toContainText("bastion.prod.io:22");

    await page.getByTestId("db-save-connection-btn").click();
    await expect(page.getByTestId("database-conn-row-db-prod-pg")).toBeVisible();

    // 2. Database Studio opens with Schema Explorer & Records Browser
    const studio = page.getByTestId("database-studio-view");
    await expect(studio).toBeVisible();
    await expect(page.getByTestId("db-table-item-users")).toBeVisible();
    await expect(page.getByTestId("db-records-grid")).toContainText("alice@prod.io");

    // 3. Switch to Structure tab -> verify columns & DDL
    await page.getByTestId("db-tab-schema").click();
    const schemaPanel = page.getByTestId("db-schema-panel");
    await expect(schemaPanel).toContainText("bigint");
    await expect(schemaPanel).toContainText("CREATE TABLE");

    // 4. Switch to Query Console -> execute SELECT
    await page.getByTestId("db-tab-console").click();
    await page.getByTestId("db-sql-editor").fill("SELECT id, email FROM users WHERE id = 1;");
    await page.getByTestId("db-run-query-btn").click();
    await expect(page.getByTestId("db-query-results")).toContainText("alice@prod.io");

    // 5. Open Export modal -> Run Export
    await page.getByTestId("db-open-export-btn").click();
    await expect(page.getByTestId("db-import-export-dialog")).toBeVisible();
    await page.getByTestId("db-run-export-btn").click();
    await expect(page.getByTestId("db-export-result")).toContainText("app_prod_dump.sql");
    await page.keyboard.press("Escape");

    // 6. Open Import modal -> Paste SQL -> Run Import
    await page.getByTestId("db-open-import-btn").click();
    await expect(page.getByTestId("db-import-export-dialog")).toBeVisible();
    await page.getByTestId("db-import-content-textarea").fill("INSERT INTO users (email) VALUES ('new@prod.io');");
    await page.getByTestId("db-run-import-btn").click();
    await expect(page.getByTestId("db-import-result")).toContainText("Imported 2 statements");
  });

  test("17. Project Create: Quick vs Existing Folder with devtool.yml parsing, HTTP default domain & linked DBs/Services", async ({ page }) => {
    const createDirArgs: string[] = [];
    await page.route("**/wails/runtime", async (route) => {
      const payload = route.request().postDataJSON() as {
        args?: { methodID?: number; args?: unknown[] };
      };
      const methodID = payload?.args?.methodID;

      if (methodID === 37667558) {
        const argPath = String(payload?.args?.args?.[0] ?? "");
        createDirArgs.push(argPath);
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify("/home/dev/workspace/quick-app"),
        });
      }
      if (methodID === 276908968) {
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify([
            {
              id: "db-shop-pg",
              name: "Shop PostgreSQL",
              driver: "postgres",
              host: "127.0.0.1",
              port: 5432,
              username: "devtool",
              password: "secret",
              database: "shop_db",
              ssh_enabled: false,
              ssh_strict_host_key: false,
              read_only: false,
            },
          ]),
        });
      }
      if (methodID === 2999458843) {
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify("/home/dev/projects/awesome-shop"),
        });
      }
      if (methodID === 1868042070) {
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            path: "/home/dev/projects/awesome-shop",
            folder_name: "awesome-shop",
            name: "awesome-shop",
            code: "AW",
            domain: "awesome-shop.test",
            use_https: false,
            has_git: true,
            branch: "feat/v2",
            runtime: "Go + Vite",
            languages: ["Go", "TypeScript", "Vue"],
            frameworks: ["Wails", "Vue.js", "Vite"],
            database_refs: ["db-shop-pg"],
            service_refs: ["postgres", "redis", "sockudo"],
            has_config_file: true,
            config_file_path: "/home/dev/projects/awesome-shop/devtool.yml",
          }),
        });
      }
      return route.fulfill({ status: 200, contentType: "application/json", body: "null" });
    });

    await page.goto("/");

    // 1. Quick create -> defaults to http:// (no HTTPS), auto-derives Rail Code, omits branch/runtime inputs
    await page.getByTestId("add-project-btn").click();
    await expect(page.locator("#proj-branch")).toHaveCount(0);
    await expect(page.locator("#proj-runtime")).toHaveCount(0);
    await page.getByTestId("new-project-name-input").fill("quick-app");
    await expect(page.getByTestId("new-project-code-input")).toHaveValue("QA");
    await expect(page.getByTestId("new-project-domain-input")).toHaveValue("quick-app.test");

    // Manual Rail Code override sticks even when project name is updated afterward
    await page.getByTestId("new-project-code-input").fill("QK");
    await page.getByTestId("new-project-name-input").fill("quick-app-v2");
    await expect(page.getByTestId("new-project-code-input")).toHaveValue("QK");
    await page.getByTestId("new-project-name-input").fill("quick-app");

    await page.getByTestId("project-link-svc-global-redis").click();
    await page.getByTestId("create-project-submit-btn").click();

    await expect(page.getByTestId("active-project-name")).toHaveText("quick-app");
    await expect(page.getByTestId("project-pill-quick-app")).toContainText("QK");
    await expect(page.getByTestId("active-project-domain")).toHaveCount(0);
    await expect(page.getByTestId("project-info-card")).toContainText("http://quick-app.test");
    await expect(page.getByTestId("active-project-branch")).toHaveCount(0);
    await expect(page.getByTestId("active-project-languages")).toHaveCount(0);
    await expect(page.getByTestId("active-project-frameworks")).toHaveCount(0);
    await expect(page.getByTestId("project-detail-git-branch")).toHaveCount(0);
    await expect(page.getByTestId("project-languages-list")).toBeVisible();
    await expect(page.getByTestId("project-frameworks-list")).toBeVisible();
    await expect(page.getByTestId("project-info-card")).not.toContainText("Runtime & Branch");
    expect(createDirArgs).toEqual(["~/workspace/quick-app"]);
    await expect(page.getByTestId("project-info-card")).toContainText("/home/dev/workspace/quick-app");

    // 2. Existing Folder mode -> pick folder -> auto-parse devtool.yml -> link DB & Services -> create
    await page.getByTestId("add-project-btn").click();
    await page.getByTestId("project-mode-existing").click();
    await page.getByTestId("pick-project-dir-btn").click();

    await expect(page.getByTestId("existing-project-path-input")).toHaveValue("/home/dev/projects/awesome-shop");
    await expect(page.getByTestId("devtool-yml-badge")).toBeVisible();
    await expect(page.getByTestId("new-project-name-input")).toHaveValue("awesome-shop");
    await expect(page.getByTestId("new-project-code-input")).toHaveValue("AW");
    await expect(page.getByTestId("new-project-domain-input")).toHaveValue("awesome-shop.test");
    await expect(page.getByTestId("detected-frameworks-preview")).toContainText("Wails");
    await expect(page.getByTestId("detected-frameworks-preview")).toContainText("Vue.js");

    await page.getByTestId("create-project-submit-btn").click();

    await expect(page.getByTestId("active-project-name")).toHaveText("awesome-shop");
    await expect(page.getByTestId("active-project-branch")).toHaveText("feat/v2");
    await expect(page.getByTestId("project-detail-git-branch")).toHaveText("feat/v2");
    await expect(page.getByTestId("active-project-domain")).toHaveCount(0);
    await expect(page.getByTestId("active-project-languages")).toHaveCount(0);
    await expect(page.getByTestId("active-project-frameworks")).toHaveCount(0);
    await expect(page.getByTestId("project-info-card")).toContainText("http://awesome-shop.test");
    const tabsBox = await page.getByTestId("tool-mode-tabs").boundingBox();
    const lastTabBox = await page.getByTestId("tool-tab-logs").boundingBox();
    expect(tabsBox).not.toBeNull();
    expect(lastTabBox).not.toBeNull();
    expect(lastTabBox!.x + lastTabBox!.width).toBeLessThanOrEqual(tabsBox!.x + tabsBox!.width + 1);
    const langList = page.getByTestId("project-languages-list");
    for (const lang of ["Go", "TypeScript", "Vue"]) {
      await expect(langList).toContainText(lang);
    }
    const fwList = page.getByTestId("project-frameworks-list");
    for (const fw of ["Wails", "Vue.js", "Vite"]) {
      await expect(fwList).toContainText(fw);
    }
    await expect(page.getByTestId("project-info-card")).not.toContainText("Runtime & Branch");

    const linkedCard = page.getByTestId("workspace-linked-resources");
    await expect(linkedCard).toBeVisible();
    await expect(linkedCard).toContainText("devtool.yml");
    await expect(linkedCard).toContainText("Shop PostgreSQL");
    await expect(linkedCard).toContainText("Sockudo");

    // Clicking linked DB chip opens Database Studio
    await page.getByTestId("linked-db-chip-db-shop-pg").click();
    await expect(page.getByTestId("database-studio-view")).toBeVisible();
    await expect(page.getByTestId("header-database-name")).toContainText("Shop PostgreSQL");

    // Clicking a project from Database Studio navigates straight back to Project Details
    await page.getByTestId("project-pill-awesome-shop").click();
    await expect(page.getByTestId("project-info-card")).toBeVisible();
    await expect(page.getByTestId("active-project-name")).toHaveText("awesome-shop");

    // Clicking a service opens Service Detail, then clicking DB opens Database Studio, then clicking another project opens its details
    await page.getByTestId("global-service-row-global-postgres").locator("button").first().click();
    await expect(page.getByTestId("service-detail-header")).toBeVisible();
    await expect(page.getByTestId("header-service-name")).toContainText("PostgreSQL");

    await page.getByTestId("database-conn-row-db-shop-pg").locator("button").first().click();
    await expect(page.getByTestId("database-studio-view")).toBeVisible();

    await page.getByTestId("project-pill-quick-app").click();
    await expect(page.getByTestId("project-info-card")).toBeVisible();
    await expect(page.getByTestId("active-project-name")).toHaveText("quick-app");
  });

  test("18. Edit and delete projects from Sidebar and Project Details with confirmation dialog, persistence, and audit log", async ({ page }) => {
    // Create alpha-shop and beta-api
    await page.getByTestId("add-project-btn").click();
    await page.getByTestId("new-project-name-input").fill("alpha-shop");
    await page.getByTestId("create-project-submit-btn").click();

    await page.getByTestId("add-project-btn").click();
    await page.getByTestId("new-project-name-input").fill("beta-api");
    await page.getByTestId("create-project-submit-btn").click();

    await expect(page.getByTestId("active-project-name")).toHaveText("beta-api");

    // Edit beta-api from Project Details card
    await page.getByTestId("project-edit-btn").click();
    await expect(page.getByTestId("project-dialog-title")).toContainText("Chỉnh sửa dự án");
    await page.getByTestId("new-project-name-input").fill("beta-platform");
    await page.getByTestId("new-project-code-input").fill("BP");
    await page.getByTestId("new-project-domain-input").fill("beta-platform.local");
    await page.getByTestId("new-project-https-switch").click();
    await page.getByTestId("project-link-svc-global-postgres").click();
    await page.getByTestId("create-project-submit-btn").click();

    await expect(page.getByTestId("active-project-name")).toHaveText("beta-platform");
    await expect(page.getByTestId("project-info-card")).toContainText("https://beta-platform.local");
    await expect(page.getByTestId("project-info-card")).toContainText("HTTPS");
    await expect(page.getByTestId("project-pill-beta-api")).toContainText("BP");
    await expect(page.getByTestId("project-pill-beta-api")).toContainText("beta-platform");
    await expect(page.getByTestId("project-service-row-global-postgres")).toBeVisible();

    // Persist edited metadata across reload
    await page.reload();
    await expect(page.getByTestId("project-pill-beta-api")).toContainText("BP");
    await expect(page.getByTestId("project-pill-beta-api")).toContainText("beta-platform");
    await page.getByTestId("project-pill-beta-api").click();
    await expect(page.getByTestId("active-project-name")).toHaveText("beta-platform");
    await expect(page.getByTestId("project-info-card")).toContainText("https://beta-platform.local");
    await expect(page.getByTestId("project-service-row-global-postgres")).toBeVisible();

    // Edit alpha-shop from Sidebar hover button
    await page.getByTestId("project-row-alpha-shop").hover();
    await page.getByTestId("edit-project-alpha-shop").click();
    await expect(page.getByTestId("project-dialog-title")).toContainText("Chỉnh sửa dự án");
    await page.getByTestId("new-project-name-input").fill("alpha-commerce");
    await page.getByTestId("create-project-submit-btn").click();
    await expect(page.getByTestId("project-pill-alpha-shop")).toContainText("alpha-commerce");

    // Cancel delete from Sidebar confirmation dialog keeps project intact
    await page.getByTestId("project-row-alpha-shop").hover();
    await page.getByTestId("delete-project-alpha-shop").click();
    const deleteDialog = page.getByTestId("delete-project-confirm-dialog");
    await expect(deleteDialog).toBeVisible();
    await expect(deleteDialog).toContainText("alpha-commerce");
    await page.getByTestId("delete-project-cancel-btn").click();
    await expect(page.getByTestId("project-row-alpha-shop")).toBeVisible();

    // Confirm delete removes alpha-shop while keeping beta-platform
    await page.getByTestId("project-row-alpha-shop").hover();
    await page.getByTestId("delete-project-alpha-shop").click();
    await expect(deleteDialog).toBeVisible();
    await page.getByTestId("delete-project-confirm-btn").click();
    await expect(page.getByTestId("project-row-alpha-shop")).toHaveCount(0);
    await expect(page.getByTestId("project-pill-beta-api")).toContainText("beta-platform");

    // Verify project.update and project.delete appear in Activity Log
    await page.getByTestId("tool-tab-logs").click();
    const auditList = page.getByTestId("audit-log-list");
    await expect(auditList).toContainText("project.update");
    await expect(auditList).toContainText("project.delete");
  });

  test("19. App Updates Settings: configure auto-check/auto-update, check for updates, show status badge, and apply self-update", async ({ page }) => {
    let savedSettings = {
      auto_check: true,
      auto_update: false,
      check_interval_hours: 6,
      include_prerelease: false,
    };
    let currentStatus: {
      state: string;
      current_version: string;
      progress_percent: number;
      message: string;
      last_checked_at?: string;
      latest?: {
        current_version: string;
        latest_version: string;
        update_available: boolean;
        release_name: string;
        release_notes: string;
        release_url: string;
        published_at: string;
        asset_name: string;
        asset_url: string;
        asset_size: number;
        checked_at: string;
      };
    } = {
      state: "idle",
      current_version: "0.1.0",
      progress_percent: 0,
      message: "Sẵn sàng kiểm tra cập nhật",
    };

    await page.route("**/wails/runtime", async (route) => {
      const payload = route.request().postDataJSON() as {
        args?: { methodID?: number; args?: unknown[] };
      };
      const methodID = payload?.args?.methodID;

      // GetUpdateSettings
      if (methodID === 255026354) {
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify(savedSettings),
        });
      }
      // UpdateUpdateSettings
      if (methodID === 3356418679) {
        const next = payload?.args?.args?.[0] as typeof savedSettings | undefined;
        if (next) savedSettings = next;
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify(savedSettings),
        });
      }
      // GetUpdateStatus
      if (methodID === 1245191753) {
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify(currentStatus),
        });
      }
      // CheckForUpdates
      if (methodID === 2399158705) {
        const latest = {
          current_version: "0.1.0",
          latest_version: "0.2.0",
          update_available: true,
          release_name: "DevTool v0.2.0",
          release_notes: "- Self-update with SHA-256 verification\n- Auto update checker",
          release_url: "https://github.com/ducconit/devtool/releases/tag/v0.2.0",
          published_at: "2026-12-03T10:00:00Z",
          asset_name: "devtool-linux-amd64.tar.gz",
          asset_url: "https://github.com/ducconit/devtool/releases/download/v0.2.0/devtool-linux-amd64.tar.gz",
          asset_size: 25 * 1024 * 1024,
          checked_at: "2026-12-03T10:05:00Z",
        };
        currentStatus = {
          state: "available",
          current_version: "0.1.0",
          progress_percent: 0,
          message: "Có bản cập nhật mới: v0.2.0",
          last_checked_at: latest.checked_at,
          latest,
        };
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify(latest),
        });
      }
      // ApplyUpdate
      if (methodID === 1755795371) {
        currentStatus = {
          ...currentStatus,
          state: "applied",
          progress_percent: 100,
          message: "Đã cập nhật lên DevTool v0.2.0. Khởi động lại ứng dụng để sử dụng.",
        };
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            success: true,
            previous_version: "0.1.0",
            new_version: "0.2.0",
            binary_path: "/usr/local/bin/devtool",
            restart_required: true,
            message: currentStatus.message,
          }),
        });
      }

      return route.fulfill({ status: 200, contentType: "application/json", body: "null" });
    });

    await page.goto("/");

    // Open System Settings -> Updates tab
    await page.getByTestId("header-settings-btn").click();
    await page.getByTestId("settings-tab-updates").click();
    await expect(page.getByTestId("update-settings-tab")).toBeVisible();
    await expect(page.getByTestId("update-current-version")).toContainText("v0.1.0");

    // Toggle auto_update and select 12h interval
    await page.getByTestId("update-auto-update-toggle").click();
    await expect(page.getByTestId("update-auto-update-toggle")).toContainText("Đang Bật");
    await page.getByTestId("update-interval-12").click();
    expect(savedSettings.auto_update).toBe(true);
    expect(savedSettings.check_interval_hours).toBe(12);

    // Check for updates -> release details + bottom status bar badge become visible
    await page.getByTestId("update-check-now-btn").click();
    await expect(page.getByTestId("update-release-details")).toContainText("DevTool v0.2.0");
    await expect(page.getByTestId("update-release-details")).toContainText("Self-update with SHA-256 verification");
    await expect(page.getByTestId("status-bar-update-badge")).toContainText("Cập nhật v0.2.0");

    // Click apply update -> restart required banner shown
    await page.getByTestId("update-apply-now-btn").click();
    await expect(page.getByTestId("update-restart-banner")).toBeVisible();
    await expect(page.getByTestId("status-bar-update-badge")).toContainText("Khởi động lại");
  });

  test("20. VPS / SSH: Import & Export hosts (OpenSSH Config / JSON) with duplicate badge and activity log", async ({ page }) => {
    let storedServers: Array<{
      id: string;
      name: string;
      host: string;
      port: number;
      user: string;
      auth_type: string;
      key_path: string;
      status: string;
      tags: string;
      created_at: string;
      updated_at: string;
    }> = [
      {
        id: "srv-existing",
        name: "existing-bastion",
        host: "203.0.113.10",
        port: 2222,
        user: "ubuntu",
        auth_type: "ssh_key",
        key_path: "~/.ssh/id_ed25519",
        status: "online",
        tags: "bastion",
        created_at: "2026-12-01T00:00:00Z",
        updated_at: "2026-12-01T00:00:00Z",
      },
    ];

    let createdServerPayloads: Array<Record<string, unknown>> = [];

    await page.route("**/wails/runtime", async (route) => {
      const payload = route.request().postDataJSON() as {
        args?: { methodID?: number; args?: unknown[] };
      };
      const methodID = payload?.args?.methodID;

      // ListServers
      if (methodID === 1543698918) {
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify(storedServers),
        });
      }
      // CreateServer
      if (methodID === 521071081) {
        const arg = (payload?.args?.args?.[0] ?? {}) as Record<string, unknown>;
        createdServerPayloads.push(arg);
        const savedPassword = typeof arg.password === "string" ? arg.password : "";
        const created = {
          id: `srv-manual-${createdServerPayloads.length}`,
          name: String(arg.name ?? ""),
          host: String(arg.host ?? ""),
          port: Number(arg.port ?? 22),
          user: String(arg.user ?? "root"),
          auth_type: String(arg.auth_type ?? "ssh_key"),
          key_path: String(arg.key_path ?? ""),
          has_password: savedPassword.length > 0,
          status: "unknown",
          tags: String(arg.tags ?? ""),
          created_at: String(arg.created_at ?? "2026-12-02T14:00:00Z"),
          updated_at: String(arg.updated_at ?? "2026-12-02T14:00:00Z"),
        };
        storedServers = [created, ...storedServers];
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify(created),
        });
      }
      // RevealServerPassword
      if (methodID === 2157562805) {
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify("s3cr3t-vps-pw"),
        });
      }
      // PreviewImportServers
      if (methodID === 3448106609) {
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            detected_format: "ssh_config",
            skipped_count: 1,
            warnings: [],
            candidates: [
              {
                name: "prod-web",
                host: "203.0.113.20",
                port: 2200,
                user: "deploy",
                auth_type: "ssh_key",
                key_path: "~/.ssh/prod_ed25519",
                tags: "Production, web",
                group: "Production",
                source_format: "ssh_config",
                already_exists: false,
              },
              {
                name: "existing-bastion",
                host: "203.0.113.10",
                port: 2222,
                user: "ubuntu",
                auth_type: "ssh_key",
                key_path: "~/.ssh/id_ed25519",
                tags: "",
                source_format: "ssh_config",
                already_exists: true,
              },
            ],
          }),
        });
      }
      // ImportServers
      if (methodID === 587751677) {
        const req = payload?.args?.args?.[0] as { items?: typeof storedServers };
        const items = Array.isArray(req?.items) ? req.items : [];
        const created = items.map((item, i) => ({
          ...item,
          id: `srv-imported-${i + 1}`,
          status: "unknown",
          created_at: "2026-12-02T12:00:00Z",
          updated_at: "2026-12-02T12:00:00Z",
        }));
        storedServers = [...created, ...storedServers];
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            imported_count: created.length,
            skipped_count: 0,
            imported: created,
          }),
        });
      }
      // ExportServers
      if (methodID === 55048560) {
        const req = (payload?.args?.args?.[0] ?? {}) as { format?: string; server_ids?: string[] };
        const format = req.format || "ssh_config";
        const ids = Array.isArray(req.server_ids) ? req.server_ids : [];
        const picked = ids.length > 0 ? storedServers.filter((s) => ids.includes(s.id)) : storedServers;
        const content =
          format === "json"
            ? JSON.stringify({ version: 1, servers: picked }, null, 2)
            : picked
                .map((s) => `Host ${s.name}\n  HostName ${s.host}\n  User ${s.user}\n  Port ${s.port}`)
                .join("\n\n");
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            format,
            filename: format === "json" ? "devtool-ssh-hosts.json" : "devtool-ssh-config.conf",
            content_type: format === "json" ? "application/json" : "text/plain",
            content,
            server_count: picked.length,
          }),
        });
      }

      return route.fulfill({ status: 200, contentType: "application/json", body: "null" });
    });

    await page.goto("/");
    await page.getByTestId("tool-tab-vps").click();
    await expect(page.getByTestId("project-vps-view")).toBeVisible();

    await page.getByTestId("vps-import-btn").click();
    await expect(page.getByTestId("import-servers-dialog")).toBeVisible();

    await page.getByTestId("import-servers-textarea").fill(
      "# Group: Production\nHost prod-web\n  HostName 203.0.113.20\n  User deploy\n  Port 2200\n  IdentityFile ~/.ssh/prod_ed25519\n",
    );
    await page.getByTestId("import-servers-preview-btn").click();

    const previewList = page.getByTestId("import-servers-preview-list");
    await expect(previewList).toBeVisible();
    await expect(previewList).toContainText("prod-web");
    await expect(previewList).toContainText("deploy@203.0.113.20:2200");
    await expect(page.getByTestId("import-candidate-duplicate-badge")).toContainText("Đã tồn tại");

    // Pre-selected count should be 1 (only non-duplicate prod-web)
    const confirmBtn = page.getByTestId("import-servers-confirm-btn");
    await expect(confirmBtn).toContainText("Import (1)");
    await confirmBtn.click();

    const vpsView = page.getByTestId("project-vps-view");
    await expect(vpsView).toContainText("prod-web");
    await expect(vpsView).toContainText("Production");
    await expect(vpsView).toContainText("web");

    // Add manual SSH host using password auth (validates encrypted password storage + Copy Pass)
    await page.getByTestId("vps-add-btn").click();
    await page.getByTestId("vps-form-name").fill("pw-db-node");
    await page.getByTestId("vps-form-host").fill("198.51.100.88");
    await page.getByTestId("vps-form-auth-select").click();
    await page.getByRole("option", { name: "password" }).click();
    await expect(page.getByTestId("vps-form-key-path")).toHaveCount(0);
    const vpsPasswordInput = page.getByTestId("vps-form-password");
    const vpsPasswordToggle = vpsPasswordInput.locator("..").locator('[data-slot="password-toggle"]');
    await expect(vpsPasswordInput).toBeVisible();
    await expect(vpsPasswordInput).toHaveAttribute("type", "password");
    await vpsPasswordToggle.click();
    await expect(vpsPasswordInput).toHaveAttribute("type", "text");
    await vpsPasswordToggle.click();
    await expect(vpsPasswordInput).toHaveAttribute("type", "password");
    await vpsPasswordInput.fill("s3cr3t-vps-pw");
    await page.getByTestId("vps-form-save-btn").click();

    await expect(vpsView).toContainText("pw-db-node");
    await expect(page.getByTestId("vps-password-badge-srv-manual-1")).toContainText("Encrypted");
    await expect(page.getByTestId("vps-copy-password-btn-srv-manual-1")).toBeVisible();
    expect(createdServerPayloads).toHaveLength(1);
    expect(createdServerPayloads[0].auth_type).toBe("password");
    expect(createdServerPayloads[0].key_path).toBe("");
    expect(createdServerPayloads[0].password).toBe("s3cr3t-vps-pw");
    expect(String(createdServerPayloads[0].created_at)).toMatch(/^\d{4}-\d{2}-\d{2}T/);
    expect(String(createdServerPayloads[0].updated_at)).toMatch(/^\d{4}-\d{2}-\d{2}T/);

    // Reveal & copy saved encrypted password (audit log must never contain plaintext)
    await page.getByTestId("vps-copy-password-btn-srv-manual-1").click();

    // Open Export dialog and verify serialized OpenSSH config preview + download closes dialog
    await page.getByTestId("vps-export-btn").click();
    await expect(page.getByTestId("export-servers-dialog")).toBeVisible();
    await expect(page.getByTestId("export-servers-preview")).toHaveValue(/Host prod-web/);
    await expect(page.getByTestId("export-servers-preview")).toHaveValue(/HostName 203\.0\.113\.20/);
    await page.getByTestId("export-servers-download-btn").click();
    await expect(page.getByTestId("export-servers-dialog")).toBeHidden();

    // Audit log records vps.import, vps.password_copy (without secret), and vps.export
    await page.getByTestId("tool-tab-logs").click();
    const auditLog = page.getByTestId("audit-log-list");
    await expect(auditLog).toContainText("vps.import");
    await expect(auditLog).toContainText("vps.password_copy");
    await expect(auditLog).toContainText("vps.export");
    await expect(auditLog).not.toContainText("s3cr3t-vps-pw");
  });

  test("21. VPS / SSH Terminal: multi-tab, horizontal & vertical split panes, interactive shell I/O, and host key trust", async ({ page }) => {
    const servers = [
      {
        id: "srv-term-1",
        name: "prod-web",
        host: "203.0.113.20",
        port: 22,
        user: "ubuntu",
        auth_type: "ssh_key",
        key_path: "~/.ssh/id_ed25519",
        has_password: false,
        status: "online",
        tags: "production",
        created_at: "2026-12-02T00:00:00Z",
        updated_at: "2026-12-02T00:00:00Z",
      },
      {
        id: "srv-term-2",
        name: "db-replica",
        host: "198.51.100.44",
        port: 2222,
        user: "postgres",
        auth_type: "password",
        key_path: "",
        has_password: true,
        status: "online",
        tags: "database",
        created_at: "2026-12-02T00:00:00Z",
        updated_at: "2026-12-02T00:00:00Z",
      },
    ];

    let sessionCounter = 0;
    let hostKeyTrusted = false;
    const closedSessions: string[] = [];

    await page.route("**/wails/runtime", async (route) => {
      const payload = route.request().postDataJSON() as {
        args?: { methodID?: number; args?: unknown[] };
      };
      const methodID = payload?.args?.methodID;

      // ListServers
      if (methodID === 1543698918) {
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify(servers),
        });
      }
      // OpenSSHTerminalSession
      if (methodID === 3772072540) {
        const req = (payload?.args?.args?.[0] ?? {}) as { server_id?: string };
        const srv = servers.find((s) => s.id === req.server_id) ?? servers[0];
        if (srv.id === "srv-term-1" && !hostKeyTrusted) {
          return route.fulfill({
            status: 200,
            contentType: "application/json",
            body: JSON.stringify({
              session_id: "",
              server_id: srv.id,
              server_name: srv.name,
              host: srv.host,
              port: srv.port,
              user: srv.user,
              status: "host_key_required",
              host_key_prompt: {
                host: "[203.0.113.20]:22",
                key_type: "ssh-ed25519",
                fingerprint: "SHA256:MockHostKeyFp999",
                public_key: "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIMockKey",
                known_hosts_path: "~/.ssh/known_hosts",
                mismatch: false,
              },
            }),
          });
        }
        sessionCounter += 1;
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            session_id: `term_${sessionCounter}`,
            server_id: srv.id,
            server_name: srv.name,
            host: srv.host,
            port: srv.port,
            user: srv.user,
            status: "connected",
          }),
        });
      }
      // TrustSSHHostKey
      if (methodID === 2177744659) {
        hostKeyTrusted = true;
        return route.fulfill({ status: 200, contentType: "application/json", body: "null" });
      }
      // PollSSHTerminalOutput
      if (methodID === 807729298) {
        const sessionID = String(payload?.args?.args?.[0] ?? "");
        const afterSeq = Number(payload?.args?.args?.[1] ?? 0);
        const promptText = "ubuntu@prod-web:~$ ";
        const b64 = Buffer.from(promptText, "utf8").toString("base64");
        const chunks =
          afterSeq === 0
            ? [{ session_id: sessionID, seq: 1, data_base64: b64, closed: false }]
            : [];
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            session_id: sessionID,
            status: "connected",
            chunks,
            next_seq: 1,
            closed: false,
          }),
        });
      }
      // WriteSSHTerminalSession / ResizeSSHTerminalSession
      if (methodID === 3036977399 || methodID === 624112808) {
        return route.fulfill({ status: 200, contentType: "application/json", body: "null" });
      }
      // CloseSSHTerminalSession
      if (methodID === 3406594960) {
        closedSessions.push(String(payload?.args?.args?.[0] ?? ""));
        return route.fulfill({ status: 200, contentType: "application/json", body: "null" });
      }

      return route.fulfill({ status: 200, contentType: "application/json", body: "null" });
    });

    await page.goto("/");
    await page.getByTestId("tool-tab-vps").click();
    await expect(page.getByTestId("project-vps-view")).toBeVisible();

    // 1. Connect SSH on prod-web -> triggers first-time host_key_required overlay -> Trust & Connect -> shell connects
    await page.getByTestId("vps-connect-btn-srv-term-1").click();
    const workspace = page.getByTestId("ssh-terminal-workspace");
    await expect(workspace).toBeVisible();

    const firstOverlay = workspace.locator('[data-testid^="terminal-hostkey-overlay-"]').first();
    await expect(firstOverlay).toContainText("SHA256:MockHostKeyFp999");
    await workspace.locator('[data-testid^="terminal-trust-hostkey-"]').first().click();
    await expect(firstOverlay).toHaveCount(0);

    await expect(workspace).toContainText("ubuntu@prod-web:~$");

    // 2. Split Right (2 panes) and Split Down (3 panes) inside Tab 1
    await page.getByTestId("ssh-terminal-toolbar-split-h").click();
    await expect(workspace.locator('[data-testid^="ssh-terminal-pane-"]')).toHaveCount(2);
    await expect(page.getByTestId("ssh-terminal-tabbar")).toContainText("2 panes");

    await page.getByTestId("ssh-terminal-toolbar-split-v").click();
    await expect(workspace.locator('[data-testid^="ssh-terminal-pane-"]')).toHaveCount(3);
    await expect(page.getByTestId("ssh-terminal-tabbar")).toContainText("3 panes");

    // 3. Open second tab via + New Tab -> switches active tab to db-replica
    await page.getByTestId("ssh-terminal-new-tab-btn").click();
    await page.getByTestId("terminal-new-tab-server-srv-term-2").click();
    await expect(workspace.locator('[data-testid^="ssh-terminal-close-tab-"]')).toHaveCount(2);
    await expect(page.getByTestId("ssh-terminal-tabbar")).toContainText("db-replica");

    // 4. Switch back to Tab 1 and close one split pane -> drops from 3 panes to 2 panes
    await workspace.locator('[data-testid^="ssh-terminal-tab-"]').filter({ hasText: "prod-web" }).first().click();
    await expect(workspace.locator('[data-testid^="ssh-terminal-pane-"]')).toHaveCount(3);
    await workspace.locator('[data-testid^="terminal-close-pane-"]').last().click();
    await expect(workspace.locator('[data-testid^="ssh-terminal-pane-"]')).toHaveCount(2);
    expect(closedSessions.length).toBeGreaterThanOrEqual(1);

    // 5. Verify Activity Log recorded vps.ssh_connect
    await page.getByTestId("tool-tab-logs").click();
    await expect(page.getByTestId("audit-log-list")).toContainText("vps.ssh_connect");
  });

  test("22. VPS / SSH Snippets: built-in bottleneck diagnostics, custom snippet CRUD, and 1-click execution", async ({ page }) => {
    const servers = [
      {
        id: "srv-snip-1",
        name: "prod-web",
        host: "203.0.113.20",
        port: 22,
        user: "ubuntu",
        auth_type: "ssh_key",
        key_path: "~/.ssh/id_ed25519",
        has_password: false,
        status: "online",
        tags: "production",
        created_at: "2026-12-02T00:00:00Z",
        updated_at: "2026-12-02T00:00:00Z",
      },
    ];

    const writtenCommands: string[] = [];
    let savedSnippetsJSON = "[]";

    await page.route("**/wails/runtime", async (route) => {
      const payload = route.request().postDataJSON() as {
        args?: { methodID?: number; args?: unknown[] };
      };
      const methodID = payload?.args?.methodID;

      // ListServers
      if (methodID === 1543698918) {
        return route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(servers) });
      }
      // OpenSSHTerminalSession (strict_host_key test bypassed or already trusted)
      if (methodID === 3772072540) {
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            session_id: "term_snip_1",
            server_id: "srv-snip-1",
            server_name: "prod-web",
            host: "203.0.113.20",
            port: 22,
            user: "ubuntu",
            status: "connected",
          }),
        });
      }
      // PollSSHTerminalOutput
      if (methodID === 807729298) {
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            session_id: "term_snip_1",
            status: "connected",
            chunks: [],
            next_seq: 1,
            closed: false,
          }),
        });
      }
      // WriteSSHTerminalSession
      if (methodID === 3036977399) {
        const b64 = String(payload?.args?.args?.[1] ?? "");
        writtenCommands.push(Buffer.from(b64, "base64").toString("utf8"));
        return route.fulfill({ status: 200, contentType: "application/json", body: "null" });
      }
      // ResizeSSHTerminalSession
      if (methodID === 624112808) {
        return route.fulfill({ status: 200, contentType: "application/json", body: "null" });
      }
      // GetSetting
      if (methodID === 2558214722) {
        const key = String(payload?.args?.args?.[0] ?? "");
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify(key === "ssh_terminal_snippets_v1" ? savedSnippetsJSON : ""),
        });
      }
      // SetSetting
      if (methodID === 3363738518) {
        const key = String(payload?.args?.args?.[0] ?? "");
        const val = String(payload?.args?.args?.[1] ?? "");
        if (key === "ssh_terminal_snippets_v1") {
          savedSnippetsJSON = val;
        }
        return route.fulfill({ status: 200, contentType: "application/json", body: "null" });
      }

      return route.fulfill({ status: 200, contentType: "application/json", body: "null" });
    });

    await page.goto("/");
    await page.getByTestId("tool-tab-vps").click();
    await expect(page.getByTestId("vps-open-snippets-btn")).toBeVisible();
    await page.getByTestId("vps-connect-btn-srv-snip-1").click();
    await expect(page.getByTestId("ssh-terminal-workspace")).toBeVisible();

    // Snippets panel opens by default on Terminal -> verify toggle close & pane quick-open re-open
    const panel = page.getByTestId("ssh-snippets-panel");
    await expect(panel).toBeVisible();
    await page.getByTestId("ssh-terminal-snippets-toggle").click();
    await expect(panel).toBeHidden();
    await page.locator('[data-testid^="terminal-pane-snippets-"]').first().click();
    await expect(panel).toBeVisible();

    await expect(page.getByTestId("ssh-snippet-card-builtin-bottleneck-all")).toBeVisible();
    await expect(page.getByTestId("ssh-snippet-card-builtin-cpu-check")).toBeVisible();
    await expect(page.getByTestId("ssh-snippet-card-builtin-disk-io")).toBeVisible();

    // 1-click Run built-in bottleneck check -> writes command + trailing newline
    await page.getByTestId("ssh-snippet-run-builtin-bottleneck-all").click();
    expect(writtenCommands.length).toBeGreaterThanOrEqual(1);
    expect(writtenCommands[0]).toContain("vmstat 1 3");
    expect(writtenCommands[0]).toContain("free -h");
    expect(writtenCommands[0].endsWith("\n")).toBe(true);

    // 1-click Paste Disk I/O snippet -> writes command WITHOUT trailing newline
    await page.getByTestId("ssh-snippet-paste-builtin-disk-io").click();
    expect(writtenCommands[1]).toContain("df -hT");
    expect(writtenCommands[1].endsWith("\n")).toBe(false);

    // Create custom snippet -> run -> delete
    await page.getByTestId("ssh-snippet-add-btn").click();
    await page.getByTestId("ssh-snippet-name-input").fill("Tail Nginx");
    await page.getByTestId("ssh-snippet-cmd-input").fill("tail -n 50 /var/log/nginx/error.log");
    await page.getByTestId("ssh-snippet-save-btn").click();

    const customCard = panel.locator('[data-testid^="ssh-snippet-card-custom_"]').first();
    await expect(customCard).toContainText("Tail Nginx");
    await customCard.locator('[data-testid^="ssh-snippet-run-custom_"]').click();
    expect(writtenCommands[2]).toBe("tail -n 50 /var/log/nginx/error.log\n");

    await customCard.locator('[data-testid^="ssh-snippet-delete-custom_"]').click();
    await expect(panel.locator('[data-testid^="ssh-snippet-card-custom_"]')).toHaveCount(0);
  });

  test("23. VPS / SSH Terminal Password Prompt: Save & Connect persists password across host-key trust and updates host card", async ({ page }) => {
    const servers = [
      {
        id: "srv-pw-1",
        name: "pw-vps",
        host: "203.0.113.30",
        port: 22,
        user: "ubuntu",
        auth_type: "password",
        key_path: "",
        has_password: false,
        status: "online",
        tags: "staging",
        created_at: "2026-12-02T00:00:00Z",
        updated_at: "2026-12-02T00:00:00Z",
      },
    ];

    let hostKeyTrusted = false;
    const openRequests: Array<{ password?: string; save_password?: boolean; strict_host_key?: boolean }> = [];

    await page.route("**/wails/runtime", async (route) => {
      const payload = route.request().postDataJSON() as {
        args?: { methodID?: number; args?: unknown[] };
      };
      const methodID = payload?.args?.methodID;

      // ListServers
      if (methodID === 1543698918) {
        return route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(servers) });
      }
      // OpenSSHTerminalSession
      if (methodID === 3772072540) {
        const reqArg = (payload?.args?.args?.[0] ?? {}) as {
          password?: string;
          save_password?: boolean;
          strict_host_key?: boolean;
        };
        openRequests.push({
          password: reqArg.password,
          save_password: reqArg.save_password,
          strict_host_key: reqArg.strict_host_key,
        });

        if (!reqArg.password && !servers[0].has_password) {
          return route.fulfill({
            status: 500,
            contentType: "text/plain",
            body: "invalid state: SSH password is required",
          });
        }

        if (!hostKeyTrusted) {
          return route.fulfill({
            status: 200,
            contentType: "application/json",
            body: JSON.stringify({
              session_id: "",
              server_id: "srv-pw-1",
              server_name: "pw-vps",
              host: "203.0.113.30",
              port: 22,
              user: "ubuntu",
              status: "host_key_required",
              host_key_prompt: {
                host: "203.0.113.30:22",
                key_type: "ssh-ed25519",
                fingerprint: "SHA256:MockPasswordHostKey",
                public_key: "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIMockPwKey",
                known_hosts_path: "~/.ssh/known_hosts",
                mismatch: false,
              },
            }),
          });
        }

        let passwordSaved = false;
        if (reqArg.save_password && reqArg.password) {
          servers[0].has_password = true;
          passwordSaved = true;
        }

        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            session_id: "term_pw_1",
            server_id: "srv-pw-1",
            server_name: "pw-vps",
            host: "203.0.113.30",
            port: 22,
            user: "ubuntu",
            status: "connected",
            password_saved: passwordSaved,
          }),
        });
      }
      // TrustSSHHostKey
      if (methodID === 2177744659) {
        hostKeyTrusted = true;
        return route.fulfill({ status: 200, contentType: "application/json", body: "null" });
      }
      // PollSSHTerminalOutput
      if (methodID === 807729298) {
        const afterSeq = Number(payload?.args?.args?.[1] ?? 0);
        const promptText = "ubuntu@pw-vps:~$ ";
        const b64 = Buffer.from(promptText, "utf8").toString("base64");
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            session_id: "term_pw_1",
            status: "connected",
            chunks: afterSeq === 0 ? [{ session_id: "term_pw_1", seq: 1, data_base64: b64, closed: false }] : [],
            next_seq: 1,
            closed: false,
          }),
        });
      }
      // WriteSSHTerminalSession / ResizeSSHTerminalSession / CloseSSHTerminalSession
      return route.fulfill({ status: 200, contentType: "application/json", body: "null" });
    });

    await page.goto("/");
    await page.getByTestId("tool-tab-vps").click();
    await expect(page.getByTestId("vps-copy-password-btn-srv-pw-1")).toHaveCount(0);

    // 1. Connect triggers password prompt with both Connect and Save & Connect
    await page.getByTestId("vps-connect-btn-srv-pw-1").click();
    const workspace = page.getByTestId("ssh-terminal-workspace");
    await expect(workspace).toBeVisible();

    const pwOverlay = workspace.locator('[data-testid^="terminal-password-overlay-"]').first();
    await expect(pwOverlay).toBeVisible();
    await expect(workspace.locator('[data-testid^="terminal-submit-password-"]').first()).toBeVisible();
    const saveConnectBtn = workspace.locator('[data-testid^="terminal-save-connect-password-"]').first();
    await expect(saveConnectBtn).toBeVisible();

    // 2. Enter password and click Save & Connect -> host_key_required -> Trust & Connect preserves save_password
    await workspace.locator('[data-testid^="terminal-password-input-"]').first().fill("my-super-secret");
    await saveConnectBtn.click();

    const hkOverlay = workspace.locator('[data-testid^="terminal-hostkey-overlay-"]').first();
    await expect(hkOverlay).toBeVisible();
    await workspace.locator('[data-testid^="terminal-trust-hostkey-"]').first().click();

    await expect(workspace).toContainText("ubuntu@pw-vps:~$");
    expect(openRequests).toHaveLength(3);
    expect(openRequests[1]).toMatchObject({ password: "my-super-secret", save_password: true });
    expect(openRequests[2]).toMatchObject({ password: "my-super-secret", save_password: true, strict_host_key: true });

    // 3. Switch back to Hosts -> ListServers reloaded and Copy Pass button is now visible
    await page.getByTestId("vps-mode-hosts").click();
    await expect(page.getByTestId("vps-copy-password-btn-srv-pw-1")).toBeVisible();
  });

  test("24. Payment / VietQR Local Emulator: CRUD projects, rotate credentials, search/paginate transactions, Mark Paid & inspect callback", async ({ page }) => {
    let serverStatus = {
      running: false,
      bind_host: "127.0.0.1",
      port: 18765,
      base_url: "http://127.0.0.1:18765",
      auto_start: false,
      started_at: "",
      last_error: "",
    };

    const projects: Array<Record<string, unknown>> = [];
    const banks = [
      { code: "MB", bin: "970422", short_name: "MBBank", full_name: "Ngân hàng TMCP Quân đội" },
      { code: "VCB", bin: "970436", short_name: "Vietcombank", full_name: "Ngân hàng TMCP Ngoại Thương Việt Nam" },
    ];

    const transactions: Array<Record<string, unknown>> = [];
    for (let i = 1; i <= 12; i++) {
      transactions.push({
        id: `vqtx_seed_${i}`,
        project_id: "vqprj_1",
        transaction_ref_id: `ref_${i}`,
        reference_number: "",
        order_id: i === 12 ? "VIPORDER" : `ORD${String(i).padStart(3, "0")}`,
        bank_code: "MB",
        bank_name: "MBBank",
        bank_account: "0852240768",
        user_bank_name: "DEVTOOL LOCAL MERCHANT",
        amount: i * 10000,
        content: i === 12 ? "VIPORDER PAY" : `THANHTOAN ${i}`,
        qr_type: 0,
        trans_type: "C",
        terminal_code: "",
        sub_terminal_code: "",
        service_code: "",
        url_link: "",
        note: "",
        sign: "",
        va_account: "VQRSEED123",
        qr_code: `00020101021238570010A00000072701270006970422011008522407680208QRIBFTTA53037045405100005802VN6304ABCD`,
        qr_link: `http://127.0.0.1:18765/vqr/qr/ref_${i}`,
        status: "PENDING",
        paid_at: "",
        callback_status: "NONE",
        callback_attempts: 0,
        last_callback_http_status: 0,
        last_callback_error: "",
        last_callback_request: "",
        last_callback_response: "",
        partner_ref_transaction_id: "",
        last_callback_at: "",
        created_at: `2026-12-04T08:${String(i).padStart(2, "0")}:00Z`,
        updated_at: `2026-12-04T08:${String(i).padStart(2, "0")}:00Z`,
      });
    }
    transactions.reverse();

    await page.route("**/wails/runtime", async (route) => {
      const payload = route.request().postDataJSON() as {
        args?: { methodID?: number; args?: unknown[] };
      };
      const methodID = payload?.args?.methodID;
      const arg0 = payload?.args?.args?.[0] as Record<string, unknown> | string | undefined;

      // GetVietQRServerStatus
      if (methodID === 3872494112) {
        return route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(serverStatus) });
      }
      // StartVietQRServer
      if (methodID === 222097162) {
        serverStatus = { ...serverStatus, running: true, started_at: "2026-12-04T08:30:00Z" };
        return route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(serverStatus) });
      }
      // StopVietQRServer
      if (methodID === 2928563082) {
        serverStatus = { ...serverStatus, running: false, started_at: "" };
        return route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(serverStatus) });
      }
      // ListSupportedVietQRBanks
      if (methodID === 3498544218) {
        return route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(banks) });
      }
      // ListVietQRProjects
      if (methodID === 1349198067) {
        return route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(projects) });
      }
      // CreateVietQRProject
      if (methodID === 3257711850) {
        const inp = (arg0 ?? {}) as Record<string, unknown>;
        const created = {
          id: "vqprj_1",
          name: String(inp.name || "Shop Local"),
          description: String(inp.description || ""),
          vietqr_username: String(inp.vietqr_username || "vqr_init_user"),
          vietqr_password: String(inp.vietqr_password || "vqsec_init_pass"),
          jwt_secret: "vqj_secret_1",
          token_ttl_seconds: Number(inp.token_ttl_seconds || 300),
          callback_base_url: String(inp.callback_base_url || ""),
          callback_token_path: String(inp.callback_token_path || "/api/token_generate"),
          callback_sync_path: String(inp.callback_sync_path || "/bank/api/transaction-sync"),
          callback_username: String(inp.callback_username || ""),
          callback_password: String(inp.callback_password || ""),
          default_bank_code: String(inp.default_bank_code || "MB"),
          default_bank_account: String(inp.default_bank_account || "0852240768"),
          default_account_name: String(inp.default_account_name || "DEVTOOL LOCAL MERCHANT"),
          enabled: true,
          created_at: "2026-12-04T08:00:00Z",
          updated_at: "2026-12-04T08:00:00Z",
        };
        projects.push(created);
        return route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(created) });
      }
      // RotateVietQRProjectCredentials
      if (methodID === 1902718635) {
        const id = String(arg0 ?? "");
        const p = projects.find((x) => x.id === id);
        if (p) {
          p.vietqr_username = "vqr_rotated_user";
          p.vietqr_password = "vqsec_rotated_pass";
        }
        return route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(p ?? null) });
      }
      // ListVietQRTransactions
      if (methodID === 903987964) {
        const f = (arg0 ?? {}) as {
          project_id?: string;
          status?: string;
          callback_status?: string;
          search?: string;
          page?: number;
          page_size?: number;
        };
        const q = String(f.search ?? "").trim().toLowerCase();
        const filtered = transactions.filter((t) => {
          if (f.project_id && t.project_id !== f.project_id) return false;
          if (f.status && t.status !== f.status) return false;
          if (f.callback_status && t.callback_status !== f.callback_status) return false;
          if (q) {
            const hay = `${t.id} ${t.order_id} ${t.content} ${t.bank_account}`.toLowerCase();
            if (!hay.includes(q)) return false;
          }
          return true;
        });
        const pageNum = Math.max(1, Number(f.page ?? 1));
        const size = Math.max(1, Number(f.page_size ?? 10));
        const start = (pageNum - 1) * size;
        const pageItems = filtered.slice(start, start + size);
        const totalPaidAmount = transactions
          .filter((t) => t.status === "PAID")
          .reduce((acc, t) => acc + Number(t.amount || 0), 0);
        return route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            items: pageItems,
            total: filtered.length,
            page: pageNum,
            page_size: size,
            total_pages: Math.max(1, Math.ceil(filtered.length / size)),
            stats: {
              total_count: transactions.length,
              pending_count: transactions.filter((t) => t.status === "PENDING").length,
              paid_count: transactions.filter((t) => t.status === "PAID").length,
              failed_callback_count: transactions.filter((t) => t.callback_status === "FAILED").length,
              total_paid_amount: totalPaidAmount,
            },
          }),
        });
      }
      // MarkVietQRTransactionPaid
      if (methodID === 1891928362) {
        const txID = String(arg0 ?? "");
        const tx = transactions.find((t) => t.id === txID);
        if (tx) {
          tx.status = "PAID";
          tx.paid_at = "2026-12-04T08:35:00Z";
          tx.reference_number = "FT998877";
          tx.callback_status = "SUCCESS";
          tx.callback_attempts = 1;
          tx.last_callback_http_status = 200;
          tx.partner_ref_transaction_id = "PARTNER-REF-88";
          tx.last_callback_request = JSON.stringify({
            orderId: tx.order_id,
            content: tx.content,
            amount: tx.amount,
            referencenumber: "FT998877",
          }, null, 2);
          tx.last_callback_response = JSON.stringify({
            error: false,
            toastMessage: "OK",
            object: { reftransactionid: "PARTNER-REF-88" },
          }, null, 2);
        }
        return route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(tx ?? null) });
      }

      return route.fulfill({ status: 200, contentType: "application/json", body: "null" });
    });

    await page.goto("/");
    await expect(page.getByTestId("sidebar-service-category-payment")).toBeVisible();
    await page.getByTestId("global-service-row-global-vietqr").locator("button").first().click();

    const deck = page.getByTestId("vietqr-control-deck");
    await expect(deck).toBeVisible();
    await expect(page.getByTestId("vietqr-server-status-badge")).toContainText("Stopped");

    // 1. Start local VietQR server
    await page.getByTestId("vietqr-server-toggle-btn").click();
    await expect(page.getByTestId("vietqr-server-status-badge")).toContainText("Running");

    // 2. Projects & Credentials CRUD + Rotate Credentials
    await page.getByTestId("vietqr-tab-projects").click();
    await page.getByTestId("vietqr-new-project-btn").click();
    await page.getByTestId("vietqr-project-name-input").fill("Shop Local");
    await page.getByTestId("vietqr-project-cb-url-input").fill("http://127.0.0.1:8080");
    await page.getByTestId("vietqr-project-save-btn").click();

    await expect(page.getByTestId("vietqr-project-card-vqprj_1")).toContainText("Shop Local");
    await expect(page.getByTestId("vietqr-project-user-vqprj_1")).toContainText("vqr_init_user");
    await page.getByTestId("vietqr-rotate-creds-vqprj_1").click();
    await expect(page.getByTestId("vietqr-project-user-vqprj_1")).toContainText("vqr_rotated_user");

    // 3. Transactions Pagination + Search + Mark Paid + Inspect Callback
    await page.getByTestId("vietqr-tab-transactions").click();
    await expect(page.getByTestId("vietqr-tx-pagination")).toContainText("Trang 1/2");
    await page.getByTestId("vietqr-page-next").click();
    await expect(page.getByTestId("vietqr-tx-pagination")).toContainText("Trang 2/2");
    await page.getByTestId("vietqr-page-prev").click();

    await page.getByTestId("vietqr-tx-search-input").fill("VIPORDER");
    await expect(page.getByTestId("vietqr-tx-row-vqtx_seed_12")).toBeVisible();
    await page.getByTestId("vietqr-mark-paid-vqtx_seed_12").click();
    await expect(page.getByTestId("vietqr-tx-row-vqtx_seed_12")).toContainText("PAID");
    await expect(page.getByTestId("vietqr-tx-row-vqtx_seed_12")).toContainText("SUCCESS");

    await page.getByTestId("vietqr-inspect-tx-vqtx_seed_12").click();
    const inspectDialog = page.getByTestId("vietqr-inspect-dialog");
    await expect(inspectDialog).toBeVisible();
    await expect(inspectDialog).toContainText("PARTNER-REF-88");
    await expect(inspectDialog).toContainText("000201010212");
  });
});
