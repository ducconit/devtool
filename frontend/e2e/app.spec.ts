import { test, expect } from "@playwright/test";

test.describe("DevTool Desktop Control Center E2E", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/");
  });

  test("1. Initial page load renders clean frameless layout and default Dashboard tab", async ({ page }) => {
    // Left Sidebar brand
    await expect(page.getByText("DevTool").first()).toBeVisible();

    // Default Browser Tab: Dashboard
    const dashboardTab = page.locator("header").getByText("Dashboard");
    await expect(dashboardTab).toBeVisible();

    // Dashboard Hero section
    await expect(page.getByRole("heading", { name: "Welcome to DevTool" })).toBeVisible();

    // Inspector button removed from header & right sidebar temporarily hidden
    await expect(page.getByTitle("Toggle Right Inspector")).toHaveCount(0);
    await expect(page.getByText("Inspector & Monitor")).toHaveCount(0);
  });

  test("2. Dashboard displays system stats and feature implementation roadmap", async ({ page }) => {
    // Check roadmap section
    await expect(page.getByRole("heading", { name: "Feature Implementation Roadmap" })).toBeVisible();

    // Check planned module cards
    await expect(page.getByText("Terminal AI Agents", { exact: true })).toBeVisible();
    await expect(page.getByText("DevOps Services", { exact: true })).toBeVisible();
    await expect(page.getByText("Domains & Local DNS", { exact: true })).toBeVisible();
    await expect(page.getByText("DSN Secrets Vault", { exact: true })).toBeVisible();
    await expect(page.getByText("VPS & Remote Servers", { exact: true })).toBeVisible();
  });

  test("3. Inspector button is removed from header and right sidebar is hidden by default", async ({ page }) => {
    // Verify button is removed from header
    await expect(page.getByTitle("Toggle Right Inspector")).toHaveCount(0);

    // Verify right sidebar is not displayed by default
    await expect(page.getByText("Inspector & Monitor")).toHaveCount(0);

    // Can be toggled open via Ctrl+K command palette
    await page.keyboard.press("Control+k");
    const toggleInspectorItem = page.getByRole("button", { name: /Toggle Right Inspector/i });
    await expect(toggleInspectorItem).toBeVisible();
    await toggleInspectorItem.click();

    // Now RightSidebar should be visible
    await expect(page.getByText("Inspector & Monitor")).toBeVisible();

    // Toggle it off again via Ctrl+K
    await page.keyboard.press("Control+k");
    await page.getByRole("button", { name: /Toggle Right Inspector/i }).click();
    await expect(page.getByText("Inspector & Monitor")).toHaveCount(0);
  });

  test("4. Global search opens dialog modal via click and Ctrl+K, filters and navigates", async ({ page }) => {
    // 1. Click Global Search button in Left Sidebar
    const searchTrigger = page.getByRole("button", { name: /search items/i }).first();
    await expect(searchTrigger).toBeVisible();
    await searchTrigger.click();

    // Verify modal dialog appears
    const modalInput = page.getByPlaceholder("Search navigation, quick actions, services... (Esc to close)");
    await expect(modalInput).toBeVisible();

    // Filter items by typing 'dashboard'
    await modalInput.fill("dashboard");
    const dashboardResult = page.getByRole("button", { name: /Dashboard/i }).first();
    await expect(dashboardResult).toBeVisible();

    // Select the item by clicking
    await dashboardResult.click();

    // Dialog should close and Dashboard tab should be visible
    await expect(modalInput).not.toBeVisible();
    await expect(page.locator("header").getByText("Dashboard")).toBeVisible();

    // 2. Test opening via Ctrl+K shortcut
    await page.keyboard.press("Control+k");
    await expect(modalInput).toBeVisible();

    // Test closing via Escape key
    await page.keyboard.press("Escape");
    await expect(modalInput).not.toBeVisible();
  });

  test("5. Seam alignment between LeftSidebar top and Tabs Header (44px) & Full-width Header", async ({ page }) => {
    // 1. LeftSidebar top header height should be 44px (h-11)
    const leftSidebarHeader = page.locator("aside").first().locator("div").first();
    const leftBox = await leftSidebarHeader.boundingBox();
    expect(leftBox).not.toBeNull();
    expect(Math.round(leftBox!.height)).toBe(44);

    // 2. Main header height should also be exactly 44px (h-11)
    const mainHeader = page.locator("header");
    const headerBox = await mainHeader.boundingBox();
    expect(headerBox).not.toBeNull();
    expect(Math.round(headerBox!.height)).toBe(44);

    // Both bottom borders must align on the exact same Y coordinate (y + height)
    const leftBottomY = Math.round(leftBox!.y + leftBox!.height);
    const headerBottomY = Math.round(headerBox!.y + headerBox!.height);
    expect(leftBottomY).toBe(headerBottomY);

    // 3. Header stretches all the way to the right edge
    const viewportSize = page.viewportSize();
    if (viewportSize) {
      expect(Math.round(headerBox!.x + headerBox!.width)).toBe(viewportSize.width);
    }

    // 4. When RightSidebar is opened, it is positioned strictly below header (top Y >= headerBottomY)
    await page.keyboard.press("Control+k");
    await page.getByRole("button", { name: /Toggle Right Inspector/i }).click();
    const rightSidebar = page.locator("aside").nth(1);
    const rightBox = await rightSidebar.boundingBox();
    expect(rightBox).not.toBeNull();
    expect(Math.round(rightBox!.y)).toBeGreaterThanOrEqual(headerBottomY);
  });

  test("6. Left sidebar toggle button is at bottom and Ctrl+B shortcut expands and collapses sidebar", async ({ page }) => {
    const leftSidebar = page.locator("aside").first();
    const initialBox = await leftSidebar.boundingBox();
    expect(initialBox).not.toBeNull();
    // Default expanded width is 256px (w-64)
    expect(Math.round(initialBox!.width)).toBe(256);

    // Verify footer displays version & build date / hash instead of SQLite
    const footer = leftSidebar.locator("div").last();
    await expect(footer).toContainText(/v\d+\.\d+\.\d+\s*-\s*\d{4}\.\d{2}\.\d{2}\s*\/\s*[a-f0-9]+/i);
    await expect(footer).not.toContainText("SQLite");

    // Verify toggle button is located at the bottom of the sidebar
    const toggleBtn = leftSidebar.getByTitle(/Collapse sidebar/i);
    await expect(toggleBtn).toBeVisible();
    const btnBox = await toggleBtn.boundingBox();
    expect(btnBox).not.toBeNull();
    // Toggle button Y coordinate should be near bottom of sidebar
    expect(btnBox!.y).toBeGreaterThan(initialBox!.height - 60);

    // 1. Test keyboard shortcut Ctrl+B to collapse
    await page.keyboard.press("Control+b");
    await page.waitForTimeout(350); // wait for 300ms transition
    const collapsedBox = await leftSidebar.boundingBox();
    expect(collapsedBox).not.toBeNull();
    // Collapsed width is 64px (w-16)
    expect(Math.round(collapsedBox!.width)).toBe(64);

    // 2. Click bottom toggle button to expand again
    const expandBtn = leftSidebar.getByTitle(/Expand sidebar/i);
    await expect(expandBtn).toBeVisible();
    await expandBtn.click();
    await page.waitForTimeout(350); // wait for transition
    const expandedBox = await leftSidebar.boundingBox();
    expect(Math.round(expandedBox!.width)).toBe(256);

    // 3. Test Ctrl+B again to toggle
    await page.keyboard.press("Control+b");
    await page.waitForTimeout(350);
    const toggledBox = await leftSidebar.boundingBox();
    expect(Math.round(toggledBox!.width)).toBe(64);
  });

  test("7. Settings page opens via Ctrl+, and sidebar click, supports theme/fonts/engine/telemetry", async ({ page }) => {
    // 1. Open Settings tab via Ctrl+, shortcut
    await page.keyboard.press("Control+,");

    // Header should now contain "Cài Đặt" tab
    const settingsTab = page.locator("header").getByText("Cài Đặt");
    await expect(settingsTab).toBeVisible();

    // Verify Settings View is rendered
    const settingsView = page.getByTestId("settings-view");
    await expect(settingsView).toBeVisible();

    // Verify no toast notification is displayed on page entry
    await expect(page.locator("[data-sonner-toast]")).toHaveCount(0);

    // Verify General Settings tab is rendered by default with 2 simplified options
    const generalCard = page.getByTestId("settings-general-card");
    await expect(generalCard).toBeVisible();
    await expect(page.getByTestId("autostart-toggle")).toBeVisible();
    await expect(page.getByTestId("run-in-background-toggle")).toBeVisible();
    await expect(page.getByTestId("tray-status-badge")).toContainText("Đang hoạt động");
    await page.screenshot({ path: "test-results/settings-general-tab.png", fullPage: true });

    // Toggle autostart option
    await page.getByTestId("autostart-toggle").click();

    // Switch to Appearance Tab
    await page.getByTestId("settings-tab-appearance").click();

    // Check Appearance card with Dracula Theme
    const appearanceCard = page.getByTestId("settings-appearance-card");
    await expect(appearanceCard).toBeVisible();
    await expect(page.getByTestId("theme-dracula-option")).toContainText("Dracula Dark");
    await expect(page.getByTestId("theme-dracula-option")).toContainText("Mặc định");

    // Check Font Size input field ("cỡ chữ chỉnh để đâu thì áp dụng đến đó nên k cần nút áp dụng")
    const customFontSizeInput = page.getByTestId("custom-font-size-input");
    await expect(customFontSizeInput).toBeVisible();
    await customFontSizeInput.fill("16");
    let rootFontSize = await page.evaluate(() => document.documentElement.style.fontSize);
    expect(rootFontSize).toBe("16px");

    // Test stepping font size (+1px)
    await page.getByTestId("increase-font-size-btn").click();
    rootFontSize = await page.evaluate(() => document.documentElement.style.fontSize);
    expect(rootFontSize).toBe("17px");

    // Test stepping font size (-1px)
    await page.getByTestId("decrease-font-size-btn").click();
    rootFontSize = await page.evaluate(() => document.documentElement.style.fontSize);
    expect(rootFontSize).toBe("16px");

    // Test reset font size to system default ("mặc định cỡ chữ theo hệ thống")
    const resetFontSizeBtn = page.getByTestId("reset-font-size-btn");
    await expect(resetFontSizeBtn).toBeVisible();
    await expect(resetFontSizeBtn).toContainText("Theo hệ thống");
    await resetFontSizeBtn.click();
    rootFontSize = await page.evaluate(() => document.documentElement.style.fontSize);
    expect(rootFontSize).toBe("");

    // Check Font Family Select-Combobox
    const comboboxTrigger = page.getByTestId("font-combobox-trigger");
    await expect(comboboxTrigger).toBeVisible();
    await comboboxTrigger.click();

    const comboboxDropdown = page.getByTestId("font-combobox-dropdown");
    await expect(comboboxDropdown).toBeVisible();
    await page.screenshot({ path: "test-results/settings-combobox-open.png", fullPage: true });

    // Verify 4 default fonts exist: JetBrains Mono, Fira Code, Roboto, Sans-serif
    await expect(page.getByTestId("default-font-jetbrains")).toContainText("JetBrains Mono");
    await expect(page.getByTestId("default-font-fira")).toContainText("Fira Code");
    await expect(page.getByTestId("default-font-roboto")).toContainText("Roboto");
    await expect(page.getByTestId("default-font-sans-serif")).toContainText("Sans-serif");

    // Select Fira Code from combobox
    await page.getByTestId("default-font-fira").click();
    await expect(comboboxDropdown).not.toBeVisible();
    let appFontFamily = await page.evaluate(() => document.documentElement.style.getPropertyValue("--app-font-family"));
    expect(appFontFamily).toContain("Fira Code");

    // Re-open combobox and type custom font name
    await comboboxTrigger.click();
    await expect(comboboxDropdown).toBeVisible();
    const comboboxSearch = page.getByTestId("font-combobox-search-input");
    await comboboxSearch.fill("Cascadia Code");
    const customApplyBtn = page.getByTestId("font-custom-apply-btn");
    await expect(customApplyBtn).toBeVisible();
    await customApplyBtn.click();
    await expect(comboboxDropdown).not.toBeVisible();

    appFontFamily = await page.evaluate(() => document.documentElement.style.getPropertyValue("--app-font-family"));
    expect(appFontFamily).toContain("Cascadia Code");

    // Check Vertical Tab Navigation: Switch to Virtualization Engine Tab
    const engineTabBtn = page.getByTestId("settings-tab-engine");
    await expect(engineTabBtn).toBeVisible();
    await engineTabBtn.click();

    // Check Virtualization Engine card and options
    const engineCard = page.getByTestId("settings-engine-card");
    await expect(engineCard).toBeVisible();
    await expect(page.getByTestId("engine-auto")).toBeVisible();
    await expect(page.getByTestId("engine-podman")).toBeVisible();
    await expect(page.getByTestId("engine-docker")).toBeVisible();
    await expect(page.getByTestId("active-engine-badge")).toBeVisible();

    // Verify Podman engine option (adapts to whether Podman is detected on host)
    const podmanCard = page.getByTestId("engine-podman");
    await expect(podmanCard).toBeVisible();
    const podmanDisabled = await podmanCard.getAttribute("aria-disabled");
    if (podmanDisabled === "true") {
      await expect(podmanCard).toContainText("Chưa cài đặt");
      await expect(podmanCard).toHaveClass(/cursor-not-allowed/);
      await podmanCard.click({ force: true });
      await expect(podmanCard).not.toHaveClass(/ring-primary/);
    } else {
      await podmanCard.click();
      await expect(podmanCard).toHaveClass(/ring-primary/);
    }

    // Verify Docker is installed and can be selected
    const dockerCard = page.getByTestId("engine-docker");
    await expect(dockerCard).toHaveAttribute("aria-disabled", "false");
    await dockerCard.click();
    await expect(dockerCard).toContainText("Docker");
    await expect(dockerCard).toHaveClass(/ring-primary/);

    // Capture screenshot of Virtualization Engine tab
    await page.screenshot({ path: "test-results/settings-engine-tab.png", fullPage: true });

    // Switch back to Auto
    const autoCard = page.getByTestId("engine-auto");
    await autoCard.click();
    await expect(autoCard).toHaveClass(/ring-primary/);

    // Check Vertical Tab Navigation: Switch to Telemetry & Diagnostics Tab
    const telemetryTabBtn = page.getByTestId("settings-tab-telemetry");
    await expect(telemetryTabBtn).toBeVisible();
    await telemetryTabBtn.click();

    // Check Telemetry & Diagnostics card
    const telemetryCard = page.getByTestId("settings-telemetry-card");
    await expect(telemetryCard).toBeVisible();

    // Switch back to Appearance Tab
    await page.getByTestId("settings-tab-appearance").click();
    await expect(page.getByTestId("settings-appearance-card")).toBeVisible();

    // Open font combobox to test scrollability of body tab setting
    await page.getByTestId("font-combobox-trigger").click();
    await expect(page.getByTestId("font-combobox-dropdown")).toBeVisible();

    // Verify scrollability of body tab setting
    const tabContent = page.getByTestId("settings-tab-content");
    await expect(tabContent).toBeVisible();
    const isScrollable = await tabContent.evaluate((el) => el.scrollHeight > el.clientHeight);
    expect(isScrollable).toBe(true);

    // Test scrolling the body of the settings tab
    await tabContent.evaluate((el) => {
      el.scrollTop = 150;
    });
    const scrolledTop = await tabContent.evaluate((el) => el.scrollTop);
    expect(scrolledTop).toBeGreaterThan(0);

    // Capture screenshot of scrolled body state
    await page.screenshot({ path: "test-results/settings-page-scrolled.png", fullPage: true });

    // Close combobox and reset scroll to top before finishing
    await page.getByTestId("font-combobox-trigger").click();
    await tabContent.evaluate((el) => {
      el.scrollTop = 0;
    });

    // Verify that saving settings does not pop up success toasts (lưu setting thành công không cần báo)
    await expect(page.locator("[data-sonner-toast]")).toHaveCount(0);

    // Capture screenshot of Settings page
    await page.screenshot({ path: "test-results/settings-page.png", fullPage: true });

    // Switch back to Dashboard tab
    await page.locator("header").getByText("Dashboard").click();
    await expect(settingsView).not.toBeVisible();

    // 2. Verify Settings is removed from sidebar and accessible via header icon button
    await expect(page.locator("aside").getByText("Cài Đặt")).toHaveCount(0);
    const headerSettingsBtn = page.getByTestId("header-settings-btn");
    await expect(headerSettingsBtn).toBeVisible();
    await headerSettingsBtn.click();
    await expect(settingsView).toBeVisible();
  });

  test("8. Notification Bell Popover displays in header, toggles popover, triggers test notification and marks as read", async ({ page }) => {
    // 1. Verify notification bell button exists in header
    const notifBtn = page.getByTestId("header-notification-btn");
    await expect(notifBtn).toBeVisible();

    // 2. Click to open notification center popover
    await notifBtn.click();
    const popover = page.getByTestId("notification-popover");
    await expect(popover).toBeVisible();

    // 3. Click test button to trigger a test notification
    const testBtn = page.getByTestId("notification-test-btn");
    await expect(testBtn).toBeVisible();
    await testBtn.click();

    // 4. Verify notification item is added to the list and badge appears
    await expect(page.getByTestId("notification-item").first()).toBeVisible();
    const badge = page.getByTestId("notification-unread-badge");
    await expect(badge).toBeVisible();

    // Capture screenshot of open notification popover
    await page.screenshot({ path: "test-results/notification-popover.png" });

    // 5. Click "Đã đọc" (mark all as read)
    const markAllBtn = page.getByTestId("notification-mark-all-read-btn");
    await expect(markAllBtn).toBeVisible();
    await markAllBtn.click();

    // Badge should be hidden after marking all as read
    await expect(badge).toHaveCount(0);

    // 6. Close popover by clicking outside
    await page.locator("header").click({ position: { x: 50, y: 20 } });
    await expect(popover).toHaveCount(0);
  });

  test("9. Notification Settings tab in SettingsView manages desktop push, sound, level filters and rejects ntfy.sh", async ({ page }) => {
    // 1. Open Settings tab via shortcut
    await page.keyboard.press("Control+,");
    const settingsView = page.getByTestId("settings-view");
    await expect(settingsView).toBeVisible();

    // 2. Switch to Notification Settings sub-tab
    const notifTabBtn = page.getByTestId("settings-tab-notifications");
    await expect(notifTabBtn).toBeVisible();
    await notifTabBtn.click();

    // 3. Verify notification settings card is displayed
    const notifSettingsTab = page.getByTestId("notification-settings-tab");
    await expect(notifSettingsTab).toBeVisible();

    // 4. Test toggling desktop notifications (off then back on)
    const desktopToggle = page.getByTestId("toggle-desktop-notifications");
    await expect(desktopToggle).toBeVisible();
    await desktopToggle.click(); // turn off
    await expect(desktopToggle).toContainText("Bật Thông Báo");

    const soundToggle = page.getByTestId("toggle-sound-notifications");
    await expect(soundToggle).toBeDisabled();

    await desktopToggle.click(); // turn back on
    await expect(desktopToggle).toContainText("Đang Bật");
    await expect(soundToggle).toBeEnabled();

    // 5. Test toggling sound notifications
    await soundToggle.click();

    // 6. Test level filters
    const filterWarning = page.getByTestId("filter-level-warning");
    await expect(filterWarning).toBeVisible();
    await filterWarning.click();

    const filterError = page.getByTestId("filter-level-error");
    await expect(filterError).toBeVisible();
    await filterError.click();

    const filterAll = page.getByTestId("filter-level-all");
    await expect(filterAll).toBeVisible();
    await filterAll.click();

    // 7. Test Webhook security policy: reject ntfy.sh
    const webhookInput = page.getByTestId("webhook-url-input");
    await expect(webhookInput).toBeVisible();
    await webhookInput.fill("https://ntfy.sh/my-forbidden-topic");
    const saveWebhookBtn = page.getByTestId("save-webhook-btn");
    await saveWebhookBtn.click();

    // Input should be wiped and toast shown
    await expect(webhookInput).toHaveValue("");

    // 8. Test sending test notification from settings tab
    const sendTestBtn = page.getByTestId("send-test-notification-btn");
    await expect(sendTestBtn).toBeVisible();
    await sendTestBtn.click();

    // Capture screenshot of notification settings tab
    await page.screenshot({ path: "test-results/settings-notifications-tab.png", fullPage: true });
  });
});
