import { test, expect } from "@playwright/test";

test("chat layout keeps the green style, settings persist, dialogs remain accessible", async ({
  page,
}) => {
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await page.emulateMedia({ colorScheme: "light", reducedMotion: "reduce" });
  await page.goto("/");
  await expect(page.getByText("Готово к подключению")).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "Разговор начинается рядом" }),
  ).toBeVisible();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "terminal");
  expect(
    await page
      .locator("html")
      .evaluate((element) => getComputedStyle(element).backgroundColor),
  ).toBe("rgb(5, 10, 7)");
  await page.screenshot({ path: "test-results/terminal-devices.png" });
  await page.getByRole("button", { name: "Открыть меню" }).click();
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
  await expect(page.getByText("Готово к подключению")).toBeVisible();
  await page.getByRole("button", { name: "Открыть меню" }).click();
  await page.getByRole("button", { name: "Настройки", exact: true }).click();
  await expect(page.getByLabel(/Время поиска/)).toHaveValue("2");
  await expect(page.locator("html")).toHaveAttribute("data-theme", "terminal");
  await page.setViewportSize({ width: 860, height: 620 });
  await expect
    .poll(() =>
      page.evaluate(() => document.documentElement.scrollWidth <= innerWidth),
    )
    .toBe(true);
  await page.keyboard.press("Escape");
  await page
    .getByRole("button", { name: "Новый разговор", exact: true })
    .click();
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
    await expect(page.getByText("Готово к подключению")).toBeVisible();
    await expect(peer.getByText("Готово к подключению")).toBeVisible();
    await page
      .getByRole("button", { name: "Новый разговор", exact: true })
      .click();
    await page
      .getByRole("button", { name: "Найти устройства", exact: true })
      .click();
    await expect(
      page.getByText("127.0.0.1:19461", { exact: true }),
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
    await page
      .getByRole("button", { name: "Новый разговор", exact: true })
      .click();
    await page
      .getByRole("button", { name: "Найти устройства", exact: true })
      .click();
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
    await expect(peer.getByText("Готово к подключению")).toBeVisible();
    await expect(page.getByText("Готово к подключению")).toBeVisible();
    await page
      .getByRole("button", { name: "Новый разговор", exact: true })
      .click();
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
test("dialog search, drafts, unread, scroll and generation reset", async ({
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
  const connect = async (port: number, remote: typeof page) => {
    await page
      .getByRole("button", { name: "Новый разговор", exact: true })
      .click();
    await page
      .getByRole("button", { name: "По IP-адресу", exact: true })
      .click();
    await page
      .getByRole("textbox", { name: "Адрес устройства" })
      .fill(`127.0.0.1:${port}`);
    await page
      .getByRole("button", { name: "Подключиться", exact: true })
      .click();
    await remote.getByRole("button", { name: "Принять", exact: true }).click();
    await expect(input).toBeEnabled();
    await expect(select(port)).toHaveAttribute("aria-pressed", "true");
  };
  try {
    await page.goto("/");
    await peer.goto("http://127.0.0.1:19451");
    await third.goto("http://127.0.0.1:19452");
    // Reset the shared backend's history left by earlier scenarios.
    await page.getByRole("button", { name: "Открыть меню" }).click();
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
    await select(19461).click();
    await expect(input).toHaveValue("Черновик первого чата");
    await select(19462).click();
    await expect(input).toHaveValue("Черновик второго чата");

    await third
      .getByRole("textbox", { name: "Сообщение", exact: true })
      .fill("Сообщение для поиска");
    await third.getByRole("button", { name: "Отправить сообщение" }).click();
    const search = page.getByRole("textbox", { name: "Поиск диалогов" });
    await search.fill("ДЛЯ ПОИСКА");
    await expect(page.locator(".conversation")).toHaveCount(1);
    await expect(select(19462)).toBeVisible();
    await search.fill("нет такого устройства");
    await expect(
      page.getByRole("heading", { name: "Ничего не найдено" }),
    ).toBeVisible();
    await page
      .getByRole("button", { name: "Очистить поиск", exact: true })
      .first()
      .click();
    await expect(page.locator(".conversation")).toHaveCount(2);
    await search.fill("19461");
    await expect(page.locator(".conversation")).toHaveCount(1);
    await page
      .getByRole("button", { name: "Очистить поиск", exact: true })
      .click();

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

    await input.evaluate((element) => {
      const clipboardData = new DataTransfer();
      clipboardData.setData("text/plain", "Первая строка\nВторая строка");
      element.dispatchEvent(
        new ClipboardEvent("paste", {
          clipboardData,
          bubbles: true,
          cancelable: true,
        }),
      );
    });
    await expect(input).toHaveValue("Первая строка Вторая строка");
    await input.press("Enter");
    await expect(input).toHaveValue("");
    await expect(third.locator(".message-bubble").last()).toContainText(
      "Первая строка Вторая строка",
    );

    // Incoming in a different chat is unread until the chat is displayed and focused.
    await select(19462).click();
    await peer
      .getByRole("textbox", { name: "Сообщение", exact: true })
      .fill("Непрочитанное сообщение");
    await peer.getByRole("button", { name: "Отправить сообщение" }).click();
    await expect(select(19461).locator(".unread-pill")).toBeVisible();
    await page.bringToFront();
    await select(19461).click();
    await expect(page.locator(".message-bubble").last()).toContainText(
      "Непрочитанное сообщение",
    );
    await expect(select(19461).locator(".unread-pill")).toHaveCount(0);
    await expect(input).toHaveValue("Черновик первого чата");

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
    await expect(select(19461)).toContainText("Новое внизу истории");
    expect(await history.evaluate((element) => element.scrollTop)).toBe(0);
    await select(19462).click();
    await select(19461).click();
    expect(await history.evaluate((element) => element.scrollTop)).toBe(0);
    await page.bringToFront();
    await page.getByRole("button", { name: "К последним сообщениям" }).click();
    await expect(page.locator(".message-bubble").last()).toContainText(
      "Новое внизу истории",
    );
    await expect(select(19461).locator(".unread-pill")).toHaveCount(0);
    await remoteInput.fill("Автопрокрутка у нижней границы");
    await peer.getByRole("button", { name: "Отправить сообщение" }).click();
    await expect(page.locator(".message-bubble").last()).toBeInViewport();
    await page.screenshot({ path: "test-results/chat-desktop.png" });

    await page.setViewportSize({ width: 860, height: 620 });
    await expect(input).toBeInViewport();
    await expect(page.locator(".message-bubble").last()).toBeInViewport();
    await page.screenshot({ path: "test-results/chat-compact.png" });
    await page.setViewportSize({ width: 390, height: 844 });
    await expect(input).toBeInViewport();
    await expect(page.locator(".message-bubble").last()).toBeInViewport();
    await page.screenshot({ path: "test-results/chat-mobile.png" });
    await page.getByRole("button", { name: "Назад к диалогам" }).click();
    await expect(search).toBeVisible();
    await expect(input).toHaveCount(0);
    await expect
      .poll(() =>
        page.evaluate(() => document.documentElement.scrollWidth <= innerWidth),
      )
      .toBe(true);
    await select(19461).click();
    await expect(input).toHaveValue("Черновик первого чата");
    await page.setViewportSize({ width: 1240, height: 820 });
    await page.getByRole("button", { name: "Открыть меню" }).click();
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
