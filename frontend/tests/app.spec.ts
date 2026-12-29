import { test, expect } from "@playwright/test";

test("chat layout uses compact dark-green theme, settings persist, dialogs remain accessible", async ({
  page,
}) => {
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await page.emulateMedia({ colorScheme: "light", reducedMotion: "reduce" });
  await page.goto("/");
  await expect(
    page.getByRole("button", { name: "Найти устройства", exact: true }),
  ).toBeEnabled();
  await expect(
    page.getByRole("button", { name: "Настройки", exact: true }),
  ).toBeVisible();
  await expect(page.locator(".home")).toBeVisible();
  await expect
    .poll(() =>
      page.evaluate(() => document.documentElement.scrollWidth <= innerWidth),
    )
    .toBe(true);
  await expect(page.locator("html")).toHaveAttribute(
    "data-theme",
    "dark-green",
  );
  await expect
    .poll(() =>
      page
        .locator("html")
        .evaluate((element) => getComputedStyle(element).backgroundColor),
    )
    .toBe("rgb(5, 10, 7)");
  await page.emulateMedia({ colorScheme: "dark", reducedMotion: "reduce" });
  await expect
    .poll(() =>
      page
        .locator("html")
        .evaluate((element) => getComputedStyle(element).backgroundColor),
    )
    .toBe("rgb(5, 10, 7)");
  await page.emulateMedia({ colorScheme: "light", reducedMotion: "reduce" });
  await page.screenshot({ path: "test-results/terminal-devices.png" });
  await page.getByRole("button", { name: "Настройки", exact: true }).click();
  await expect(
    page.getByRole("group", { name: "Тема оформления" }),
  ).toHaveCount(0);
  await expect(
    page.getByRole("button", { name: "Переключить тему" }),
  ).toHaveCount(0);
  await page.getByLabel(/Время поиска/).fill("2");
  await page.getByRole("button", { name: "Сохранить настройки" }).click();
  await expect(
    page.getByText("Настройки сохранены", { exact: true }),
  ).toBeVisible();
  await page.getByRole("button", { name: "Закрыть уведомление" }).click();
  await page.screenshot({ path: "test-results/terminal-settings.png" });
  await page.reload();
  await expect(
    page.getByRole("button", { name: "Найти устройства", exact: true }),
  ).toBeEnabled();
  await page.getByRole("button", { name: "Настройки", exact: true }).click();
  await expect(page.getByLabel(/Время поиска/)).toHaveValue("2");
  await expect(page.locator("html")).toHaveAttribute(
    "data-theme",
    "dark-green",
  );
  await page.setViewportSize({ width: 860, height: 620 });
  await expect
    .poll(() =>
      page.evaluate(() => document.documentElement.scrollWidth <= innerWidth),
    )
    .toBe(true);
  await page.keyboard.press("Escape");
  await page.getByRole("button", { name: "По IP-адресу", exact: true }).click();
  await expect(page.getByRole("dialog")).toBeVisible();
  await expect(
    page.getByRole("textbox", { name: "Адрес устройства" }),
  ).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog")).toHaveCount(0);
  expect(errors).toEqual([]);
});

test("two real instances discover, reject, accept, exchange messages and disconnect", async ({
  page,
  browser,
}) => {
  const context = await browser.newContext({
    viewport: { width: 1240, height: 820 },
  });
  const peer = await context.newPage();
  try {
    await peer.goto("http://127.0.0.1:19451");
    await page.goto("/");
    await expect(
      page.getByRole("button", { name: "Найти устройства", exact: true }),
    ).toBeEnabled();
    await expect(
      peer.getByRole("button", { name: "Найти устройства", exact: true }),
    ).toBeEnabled();
    await page
      .getByRole("button", { name: "Найти устройства", exact: true })
      .click();
    await expect(
      page
        .locator(".device-card")
        .getByText("127.0.0.1:19461", { exact: true }),
    ).toBeVisible();
    await page.screenshot({ path: "test-results/chat-discovery.png" });
    await page
      .getByRole("button", { name: "Подключиться", exact: true })
      .click();
    await expect(
      peer.getByText("Новое устройство хочет подключиться"),
    ).toBeVisible();
    await expect(
      page.getByRole("textbox", { name: "Сообщение", exact: true }),
    ).toBeDisabled();
    await expect(
      page.getByText("Соединение установлено", { exact: true }),
    ).toHaveCount(0);
    await peer.getByRole("button", { name: "Отклонить", exact: true }).click();
    await expect(page.getByRole("alert")).toContainText(
      "Собеседник отклонил подключение",
    );
    await page.getByRole("button", { name: "Назад", exact: true }).click();
    await page
      .getByRole("button", { name: "Найти устройства", exact: true })
      .click();
    await expect(
      page
        .locator(".device-card")
        .getByText("127.0.0.1:19461", { exact: true }),
    ).toBeVisible();
    await page
      .getByRole("button", { name: "Подключиться", exact: true })
      .click();
    await peer.getByRole("button", { name: "Принять", exact: true }).click();
    await expect(
      page.getByRole("textbox", { name: "Сообщение", exact: true }),
    ).toBeEnabled();
    await page
      .getByRole("textbox", { name: "Сообщение", exact: true })
      .fill("Привет из первого окна!");
    await page.getByRole("button", { name: "Отправить сообщение" }).click();
    await expect(
      peer.getByText("Привет из первого окна!", { exact: true }).last(),
    ).toBeVisible();
    await peer
      .getByRole("textbox", { name: "Сообщение", exact: true })
      .fill("Всё работает — отвечаю 👋");
    await peer.getByRole("button", { name: "Отправить сообщение" }).click();
    await expect(
      page.getByText("Всё работает — отвечаю 👋", { exact: true }).last(),
    ).toBeVisible();
    if (
      await page
        .getByRole("button", { name: "Закрыть уведомление" })
        .isVisible()
    )
      await page.getByRole("button", { name: "Закрыть уведомление" }).click();
    await page.screenshot({ path: "test-results/terminal-chat.png" });
    await page.getByLabel("Меню чата", { exact: true }).click();
    await page.getByRole("button", { name: "Отключить устройство" }).click();
    await page
      .getByRole("dialog")
      .getByRole("button", { name: "Отключить", exact: true })
      .click();
    await expect(
      page.getByRole("textbox", { name: "Сообщение", exact: true }),
    ).toBeDisabled();
    await expect(
      peer.getByRole("textbox", { name: "Сообщение", exact: true }),
    ).toBeDisabled();
  } finally {
    await context.close();
  }
});

test("manual connection can be canceled while waiting for approval", async ({
  page,
  browser,
}) => {
  const context = await browser.newContext();
  const peer = await context.newPage();
  try {
    await peer.goto("http://127.0.0.1:19451");
    await page.goto("/");
    await expect(
      peer.getByRole("button", { name: "Найти устройства", exact: true }),
    ).toBeEnabled();
    await expect(
      page.getByRole("button", { name: "Найти устройства", exact: true }),
    ).toBeEnabled();
    await page
      .getByRole("button", { name: "По IP-адресу", exact: true })
      .click();
    await page
      .getByRole("textbox", { name: "Адрес устройства" })
      .fill("127.0.0.1:19461");
    await page
      .getByRole("dialog")
      .getByRole("button", { name: "Подключиться", exact: true })
      .click();
    await expect(
      peer.getByText("Новое устройство хочет подключиться"),
    ).toBeVisible();
    await expect(page.getByText("Ожидаем решения собеседника…")).toBeVisible();
    await page
      .getByRole("dialog")
      .getByRole("button", { name: "Отмена", exact: true })
      .click();
    await expect(page.getByRole("dialog")).toHaveCount(0);
    await expect(
      peer.getByText("Новое устройство хочет подключиться"),
    ).toHaveCount(0);
  } finally {
    await context.close();
  }
});

// Exercise multiple real connections: UI state must stay attached to its chat.
test("drafts, unread, scroll and generation reset", async ({
  page,
  browser,
}) => {
  test.setTimeout(90000);
  page.setDefaultTimeout(10000);
  const context = await browser.newContext();
  const peer = await context.newPage();
  const third = await context.newPage();
  const input = page.getByRole("textbox", { name: "Сообщение", exact: true });
  const select = (port: number) =>
    page.getByRole("button", { name: `Диалог 127.0.0.1:${port}`, exact: true });
  const goHome = async () => {
    const back = page.getByRole("button", { name: "Назад", exact: true });
    if (await back.isVisible()) await back.click();
  };
  const connect = async (port: number, remote: typeof page) => {
    await goHome();
    const remoteBack = remote.getByRole("button", {
      name: "Назад",
      exact: true,
    });
    if (await remoteBack.isVisible()) await remoteBack.click();
    await page
      .getByRole("button", { name: "По IP-адресу", exact: true })
      .click();
    await page
      .getByRole("textbox", { name: "Адрес устройства" })
      .fill(`127.0.0.1:${port}`);
    await page
      .getByRole("dialog")
      .getByRole("button", { name: "Подключиться", exact: true })
      .click();
    await remote.getByRole("button", { name: "Принять", exact: true }).click();
    await expect(input).toBeEnabled();
    await expect(page.getByRole("dialog")).toHaveCount(0);
  };
  try {
    await page.goto("/");
    await peer.goto("http://127.0.0.1:19451");
    await third.goto("http://127.0.0.1:19452");
    await expect(
      page.getByRole("button", { name: "Найти устройства", exact: true }),
    ).toBeEnabled();
    // Reset the shared backend's history left by earlier scenarios.
    await page.getByRole("button", { name: "Настройки", exact: true }).click();
    await page
      .getByRole("textbox", { name: /^Адрес поиска/ })
      .fill("127.0.0.1:19472");
    await page.getByRole("button", { name: "Сохранить настройки" }).click();
    await expect(
      page.getByText("Настройки сохранены", { exact: true }),
    ).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(page.locator(".conversation")).toHaveCount(0);
    await connect(19461, peer);
    await input.fill("Черновик первого чата");
    await connect(19462, third);
    await expect(input).toHaveValue("");
    await input.fill("Черновик второго чата");
    await goHome();
    await select(19461).click();
    await expect(input).toHaveValue("Черновик первого чата");
    await goHome();
    await select(19462).click();
    await expect(input).toHaveValue("Черновик второго чата");

    // An unsuccessful RPC must not erase the draft or claim it was sent.
    await page.route("**/wails/runtime", async (route) => {
      const body = route.request().postDataJSON();
      if (body?.args?.methodName?.endsWith(".Send"))
        await route.fulfill({
          status: 500,
          contentType: "application/json",
          body: JSON.stringify({
            kind: "RuntimeError",
            message: "Проверочная ошибка отправки",
          }),
        });
      else await route.continue();
    });
    await page.getByRole("button", { name: "Отправить сообщение" }).click();
    await expect(page.getByRole("alert")).toContainText(
      "Проверочная ошибка отправки",
    );
    await expect(input).toHaveValue("Черновик второго чата");
    await page.unroute("**/wails/runtime");
    await page.getByRole("button", { name: "Закрыть уведомление" }).click();
    await page.getByRole("button", { name: "Отправить сообщение" }).click();
    await expect(input).toHaveValue("");
    await expect(third.locator(".message-bubble").last()).toContainText(
      "Черновик второго чата",
    );

    const multiline = "  Первая строка\n\n  Вторая строка";
    await input.fill(multiline);
    await input.press("Enter");
    await expect(input).toHaveValue(multiline + "\n");
    await input.press("Control+Enter");
    await expect(input).toHaveValue("");
    await expect(third.locator(".message-bubble p").last()).toHaveText(
      /^  Первая строка\n\n  Вторая строка\n$/,
    );

    // Incoming in a different chat is unread until the chat is displayed and focused.
    await peer
      .getByRole("textbox", { name: "Сообщение", exact: true })
      .fill("Непрочитанное сообщение");
    await peer.getByRole("button", { name: "Отправить сообщение" }).click();
    await goHome();
    await expect(select(19461).locator(".unread-pill")).toBeVisible();
    await page.bringToFront();
    await select(19461).click();
    await expect(page.locator(".message-bubble").last()).toContainText(
      "Непрочитанное сообщение",
    );
    await expect(input).toHaveValue("Черновик первого чата");
    await goHome();
    await expect(select(19461).locator(".unread-pill")).toHaveCount(0);
    await select(19461).click();

    // Fill the history using actual sends, then verify incoming does not move a reader.
    const remoteInput = peer.getByRole("textbox", {
      name: "Сообщение",
      exact: true,
    });
    for (let index = 0; index < 18; index++) {
      await remoteInput.fill(
        `Длинное сообщение ${index}: ` +
          "Читаем переписку без скачков. ".repeat(12),
      );
      await peer.getByRole("button", { name: "Отправить сообщение" }).click();
      await expect(remoteInput).toHaveValue("");
    }
    await page.bringToFront();
    const history = page.getByLabel("История сообщений", { exact: true });
    await history.evaluate((element) => {
      element.scrollTop = 0;
      element.dispatchEvent(new Event("scroll"));
    });
    await expect(
      page.getByRole("button", { name: "К последним сообщениям" }),
    ).toBeVisible();
    await remoteInput.fill("Новое внизу истории");
    await peer.getByRole("button", { name: "Отправить сообщение" }).click();
    await expect(history).toContainText("Новое внизу истории");
    expect(await history.evaluate((element) => element.scrollTop)).toBe(0);
    await goHome();
    await expect(select(19461)).toContainText("Новое внизу истории");
    await select(19462).click();
    await goHome();
    await select(19461).click();
    expect(await history.evaluate((element) => element.scrollTop)).toBe(0);
    await page.bringToFront();
    await page.getByRole("button", { name: "К последним сообщениям" }).click();
    await expect(page.locator(".message-bubble").last()).toContainText(
      "Новое внизу истории",
    );
    await goHome();
    await expect(select(19461).locator(".unread-pill")).toHaveCount(0);
    await select(19461).click();
    await remoteInput.fill("Автопрокрутка у нижней границы");
    await peer.getByRole("button", { name: "Отправить сообщение" }).click();
    await expect(page.locator(".message-bubble").last()).toBeInViewport();
    await page.screenshot({ path: "test-results/chat-desktop.png" });

    await page.setViewportSize({ width: 860, height: 620 });
    await expect(input).toBeInViewport();
    await expect(page.locator(".message-bubble").last()).toBeInViewport();
    await page.screenshot({ path: "test-results/chat-compact.png" });
    await expect(select(19461)).toHaveAttribute("aria-pressed", "true");
    await select(19462).click();
    await expect(input).toHaveValue("");
    await select(19461).click();
    await expect(input).toHaveValue("Черновик первого чата");
    await page.setViewportSize({ width: 560, height: 640 });
    await expect(page.locator(".home")).toBeHidden();
    await expect(page.locator(".chat-panel")).toBeVisible();
    await expect(input).toBeInViewport();
    await expect(page.locator(".message-bubble").last()).toBeInViewport();
    await expect
      .poll(() =>
        page.evaluate(() => document.documentElement.scrollWidth <= innerWidth),
      )
      .toBe(true);
    await page.screenshot({ path: "test-results/chat-compact-window.png" });
    await page.setViewportSize({ width: 500, height: 560 });
    await expect(page.locator(".chat-panel")).toBeVisible();
    await expect(input).toBeInViewport();
    await expect(page.locator(".message-bubble").last()).toBeInViewport();
    await expect
      .poll(() =>
        page.evaluate(() => document.documentElement.scrollWidth <= innerWidth),
      )
      .toBe(true);
    await page.screenshot({ path: "test-results/chat-min-window.png" });
    await goHome();
    await expect(page.locator(".home")).toBeVisible();
    await expect
      .poll(() =>
        page.evaluate(() => document.documentElement.scrollWidth <= innerWidth),
      )
      .toBe(true);
    await select(19462).click();
    await expect(input).toHaveValue("");
    await goHome();
    await select(19461).click();
    await expect(input).toHaveValue("Черновик первого чата");
    await page.setViewportSize({ width: 1240, height: 820 });
    await goHome();
    await page.getByRole("button", { name: "Настройки", exact: true }).click();
    await page
      .getByRole("textbox", { name: /^Адрес поиска/ })
      .fill("127.0.0.1:19471");
    await page.getByRole("button", { name: "Сохранить настройки" }).click();
    await expect(
      page.getByText("Настройки сохранены", { exact: true }),
    ).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(page.locator(".conversation")).toHaveCount(0);
    await expect(input).toHaveCount(0);
    await connect(19461, peer);
    await expect(input).toHaveValue("");
  } finally {
    await context.close();
  }
});
