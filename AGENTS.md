# local-sender

Общие правила работы и делегирования — в `~/.codex/AGENTS.md`; команды и шаблоны DSH — в навыке `dsh-delegation`. Здесь указаны особенности проекта.

- Go + Wails 3; React/TypeScript/Vite в `frontend/src`; окно в `cmd/desktop`; адаптер в `internal/desktop`; сеть в `internal/connect` и `internal/discovery`; сценарии в `internal/usecase`.
- Сохраняй русский интерфейс, тёмно-зелёную палитру и компоновку чата: диалоги слева, переписка справа. Основной шрифт — системный sans-serif, адреса — моноширинные.
- Запуск: `npm --prefix frontend ci`, затем `npm --prefix frontend run desktop:run`.
- Проверки по затронутой области: `npm --prefix frontend run build`, `go test ./...`, `go test -race ./...`, `npm --prefix frontend run test:e2e`. Для Linux desktop нужны GTK4/WebKitGTK 6; для E2E — установленный Chromium Playwright (подробности в README.md).
- Не запускай все проверки ради правки документации. Не коммить и не публикуй изменения без поручения пользователя.
