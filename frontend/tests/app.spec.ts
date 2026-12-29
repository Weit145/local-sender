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
    await input.fill("  Первая строка");
    await input.press("Shift+Enter");
    await input.press("Shift+Enter");
    await input.pressSequentially("  Вторая строка");
    await expect(input).toHaveValue(multiline);
    await input.press("Enter");
    await expect(input).toHaveValue("");
    await expect(third.locator(".message-bubble p").last()).toHaveText(
      multiline,
    );

    const compatibilityMultiline = "Через Control+Enter\nвторая строка";
    await input.fill(compatibilityMultiline);
    await input.press("Control+Enter");
    await expect(input).toHaveValue("");
    await expect(third.locator(".message-bubble p").last()).toHaveText(
      compatibilityMultiline,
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

test("file messages send, show size, save, open and keep drafts with busy states", async ({
  page,
  browser,
}) => {
  test.setTimeout(90000);
  const context = await browser.newContext({
    viewport: { width: 1240, height: 820 },
  });
  const peer = await context.newPage();
  const longName = "Очень-длинное-имя-файла-с-документами-и-архивом-2026.pdf";
  const outgoingName = "отчёт-за-2026.txt";
  type FileMessage = {
    id: number;
    connectionID: string;
    text: string;
    outgoing: boolean;
    time: string;
    fileName: string;
    fileSize: number;
    fileAvailable: boolean;
  };
  let generation = -1;
  let synthetic: FileMessage[] = [];
  let incomingAdded = false;
  let nextID = 900100;
  let outgoingID = 0;
  let sendCalls = 0;
  let saveIDs: number[] = [];
  let openIDs: number[] = [];
  let failSend = false;
  let cancelSend = false;
  let failSave = false;
  let failOpen = false;
  let sendGate: Promise<void> | null = null;
  let saveGate: Promise<void> | null = null;
  let openGate: Promise<void> | null = null;
  const deferred = () => {
    let resolve!: () => void;
    const promise = new Promise<void>((done) => {
      resolve = done;
    });
    return { promise, resolve };
  };
  const setAvailable = (id: number, available: boolean) => {
    const message = synthetic.find((item) => item.id === id);
    if (message) message.fileAvailable = available;
  };
  let sendReached = deferred();
  let saveReached = deferred();
  let openReached = deferred();

  await page.route("**/wails/runtime", async (route) => {
    const body = route.request().postDataJSON();
    const method: string = body?.args?.methodName ?? "";
    if (method.endsWith(".SendFile")) {
      sendCalls += 1;
      sendReached.resolve();
      if (sendGate) await sendGate;
      if (failSend) {
        failSend = false;
        await route.fulfill({
          status: 500,
          contentType: "application/json",
          body: JSON.stringify({
            kind: "RuntimeError",
            message: "Не удалось отправить файл",
          }),
        });
        return;
      }
      if (cancelSend) {
        cancelSend = false;
        await route.fulfill({
          status: 200,
          contentType: "application/json",
          body: "null",
        });
        return;
      }
      outgoingID = nextID++;
      synthetic.push({
        id: outgoingID,
        connectionID: String(body.args.args?.[0] ?? ""),
        text: outgoingName,
        outgoing: true,
        time: new Date().toISOString(),
        fileName: outgoingName,
        fileSize: 2560,
        fileAvailable: true,
      });
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: "null",
      });
      return;
    }
    if (method.endsWith(".SaveFile")) {
      const messageID = Number(body.args.args?.[0]);
      saveIDs.push(messageID);
      saveReached.resolve();
      if (saveGate) await saveGate;
      if (failSave) {
        failSave = false;
        await route.fulfill({
          status: 500,
          contentType: "application/json",
          body: JSON.stringify({
            kind: "RuntimeError",
            message: "Не удалось сохранить файл",
          }),
        });
        return;
      }
      setAvailable(messageID, true);
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: "null",
      });
      return;
    }
    if (method.endsWith(".OpenFile")) {
      const messageID = Number(body.args.args?.[0]);
      openIDs.push(messageID);
      openReached.resolve();
      if (openGate) await openGate;
      if (failOpen) {
        failOpen = false;
        setAvailable(messageID, false);
        await route.fulfill({
          status: 500,
          contentType: "application/json",
          body: JSON.stringify({
            kind: "RuntimeError",
            message: "Файл удалён с устройства",
          }),
        });
        return;
      }
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: "null",
      });
      return;
    }
    if (method.endsWith(".Snapshot") || method.endsWith(".Initialize")) {
      const response = await route.fetch();
      const state = await response.json();
      if (state.generation !== generation) {
        generation = state.generation;
        synthetic = [];
        incomingAdded = false;
      }
      const target = state.connections?.find(
        (connection: { Status: string }) => connection.Status === "connected",
      );
      if (target && !incomingAdded) {
        incomingAdded = true;
        synthetic.push(
          {
            id: 900000,
            connectionID: target.ID,
            text: longName,
            outgoing: false,
            time: new Date().toISOString(),
            fileName: longName,
            fileSize: 1572864,
            fileAvailable: false,
          },
          {
            id: 900001,
            connectionID: target.ID,
            text: "пустой.txt",
            outgoing: false,
            time: new Date().toISOString(),
            fileName: "пустой.txt",
            fileSize: 0,
            fileAvailable: false,
          },
        );
      }
      state.messages = [...(state.messages ?? []), ...synthetic];
      await route.fulfill({ response, json: state });
      return;
    }
    await route.continue();
  });

  try {
    await peer.goto("http://127.0.0.1:19451");
    await page.goto("/");
    await expect(
      page.getByRole("button", { name: "Найти устройства", exact: true }),
    ).toBeEnabled();
    await page.getByRole("button", { name: "Настройки", exact: true }).click();
    const search = page.getByRole("textbox", { name: /^Адрес поиска/ });
    const current = await search.inputValue();
    await search.fill(
      current === "127.0.0.1:19472" ? "127.0.0.1:19473" : "127.0.0.1:19472",
    );
    await page.getByRole("button", { name: "Сохранить настройки" }).click();
    await expect(
      page.getByText("Настройки сохранены", { exact: true }),
    ).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(page.locator(".conversation")).toHaveCount(0);

    const input = page.getByRole("textbox", {
      name: "Сообщение",
      exact: true,
    });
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
    await peer.getByRole("button", { name: "Принять", exact: true }).click();
    await expect(input).toBeEnabled();

    const longRow = page.locator(".message-row").filter({ hasText: longName });
    await expect(longRow).toBeVisible();
    await expect(longRow).toContainText("1,5 МиБ");
    await expect(
      page.locator(".message-row").filter({ hasText: "пустой.txt" }),
    ).toContainText("0 Б");
    await expect(
      longRow.getByRole("button", { name: /Сохранить/ }),
    ).toBeVisible();
    await expect(longRow.getByRole("button", { name: /Открыть/ })).toHaveCount(
      0,
    );

    await input.fill("Черновик перед файлом");
    const attach = page.getByRole("button", { name: /Прикрепить файл/ });
    await expect(attach).toBeEnabled();
    await expect(attach).toHaveAttribute("title", "Прикрепить файл до 10 МиБ");

    failSend = true;
    await attach.click();
    await expect(page.getByRole("alert")).toContainText(
      "Не удалось отправить файл",
    );
    await expect(input).toHaveValue("Черновик перед файлом");
    await expect(
      page.locator(".message-row.outgoing").filter({ hasText: outgoingName }),
    ).toHaveCount(0);
    await page.getByRole("button", { name: "Закрыть уведомление" }).click();

    cancelSend = true;
    await attach.click();
    await expect.poll(() => sendCalls).toBe(2);
    await expect(attach).toBeEnabled();
    await expect(page.getByRole("alert")).toHaveCount(0);
    await expect(
      page.locator(".message-row.outgoing").filter({ hasText: outgoingName }),
    ).toHaveCount(0);
    await expect(input).toHaveValue("Черновик перед файлом");

    const sendWait = deferred();
    sendGate = sendWait.promise;
    sendReached = deferred();
    await attach.click();
    await sendReached.promise;
    await expect(attach).toBeDisabled();
    await expect(attach.locator(".spin")).toBeVisible();
    expect(sendCalls).toBe(3);
    sendWait.resolve();
    sendGate = null;
    const outgoingRow = page
      .locator(".message-row.outgoing")
      .filter({ hasText: outgoingName });
    await expect(outgoingRow).toBeVisible();
    await expect(outgoingRow).toContainText("2,5 КиБ");
    await expect(
      outgoingRow.getByRole("button", { name: /Открыть/ }),
    ).toBeVisible();
    await expect(
      outgoingRow.getByRole("button", { name: /Сохранить/ }),
    ).toHaveCount(0);
    await expect(input).toHaveValue("Черновик перед файлом");
    await expect(attach).toBeEnabled();

    const saveButton = longRow.getByRole("button", { name: /Сохранить/ });
    await expect(saveButton).toBeVisible();
    failSave = true;
    await saveButton.click();
    await expect(page.getByRole("alert")).toContainText(
      "Не удалось сохранить файл",
    );
    await expect(saveButton).toBeEnabled();
    await expect(input).toHaveValue("Черновик перед файлом");
    await page.getByRole("button", { name: "Закрыть уведомление" }).click();

    const saveWait = deferred();
    saveGate = saveWait.promise;
    saveReached = deferred();
    await saveButton.click();
    await saveReached.promise;
    await expect(saveButton).toBeDisabled();
    await expect(saveButton.locator(".spin")).toBeVisible();
    saveWait.resolve();
    saveGate = null;
    const openButton = longRow.getByRole("button", { name: /Открыть/ });
    await expect(openButton).toBeVisible();
    await expect(
      longRow.getByRole("button", { name: /Сохранить/ }),
    ).toHaveCount(0);
    await expect(
      longRow.getByRole("button", { name: longName, exact: true }),
    ).toBeVisible();
    await expect(openButton).toBeEnabled();
    await expect(page.getByRole("alert")).toHaveCount(0);
    expect(saveIDs).toEqual([900000, 900000]);

    const openWait = deferred();
    openGate = openWait.promise;
    openReached = deferred();
    await longRow.getByRole("button", { name: longName, exact: true }).click();
    await openReached.promise;
    await expect(openButton).toBeDisabled();
    await expect(openButton.locator(".spin")).toBeVisible();
    openWait.resolve();
    openGate = null;
    await expect(openButton).toBeEnabled();
    await expect(input).toHaveValue("Черновик перед файлом");
    expect(openIDs).toEqual([900000]);
    expect(saveIDs).toEqual([900000, 900000]);

    failOpen = true;
    await openButton.click();
    await expect(page.getByRole("alert")).toContainText(
      "Файл удалён с устройства",
    );
    await expect(
      longRow.getByRole("button", { name: /Сохранить/ }),
    ).toBeVisible();
    await expect(longRow.getByRole("button", { name: /Открыть/ })).toHaveCount(
      0,
    );
    await expect(input).toHaveValue("Черновик перед файлом");
    expect(openIDs).toEqual([900000, 900000]);
    await page.getByRole("button", { name: "Закрыть уведомление" }).click();

    await longRow.getByRole("button", { name: /Сохранить/ }).click();
    await expect(
      longRow.getByRole("button", { name: /Открыть/ }),
    ).toBeVisible();
    expect(saveIDs).toEqual([900000, 900000, 900000]);

    await outgoingRow.getByRole("button", { name: /Открыть/ }).click();
    await expect.poll(() => openIDs).toEqual([900000, 900000, outgoingID]);
    expect(saveIDs).toEqual([900000, 900000, 900000]);
    await expect(page.getByRole("alert")).toHaveCount(0);

    failOpen = true;
    await outgoingRow.getByRole("button", { name: /Открыть/ }).click();
    await expect(page.getByRole("alert")).toContainText(
      "Файл удалён с устройства",
    );
    await expect(outgoingRow.getByRole("button")).toHaveCount(0);
    await expect(
      outgoingRow.getByRole("button", { name: /Сохранить/ }),
    ).toHaveCount(0);
    await outgoingRow.locator(".file-info strong").click();
    await expect
      .poll(() => openIDs)
      .toEqual([900000, 900000, outgoingID, outgoingID]);
    await page.getByRole("button", { name: "Закрыть уведомление" }).click();

    await page.setViewportSize({ width: 500, height: 560 });
    await longRow.scrollIntoViewIfNeeded();
    await expect(
      longRow.getByRole("button", { name: /Открыть/ }),
    ).toBeInViewport();
    await expect(attach).toBeInViewport();
    await expect
      .poll(() =>
        page.evaluate(() => document.documentElement.scrollWidth <= innerWidth),
      )
      .toBe(true);
    const truncated = await longRow
      .locator(".file-info strong")
      .evaluate((element) => {
        const style = getComputedStyle(element);
        return (
          style.textOverflow === "ellipsis" &&
          element.scrollWidth > element.clientWidth
        );
      });
    expect(truncated).toBe(true);
  } finally {
    await context.close();
  }
});
