import { createPortal } from "react-dom";
import { Dialog } from "./Dialog";
import { DiscoveryPanel } from "./DiscoveryPanel";
import { SettingsPanel } from "./SettingsPanel";
import { useCallback, useEffect, useRef, useState } from "react";
import {
  ArrowDownLeft,
  ArrowRight,
  ArrowUpRight,
  Check,
  CircleHelp,
  Loader2,
  MessageCircle,
  Monitor,
  Network,
  Plus,
  Search,
  SlidersHorizontal,
  Wifi,
  X,
} from "lucide-react";
import { ConversationList, ChatPanel } from "./Chat";
import { useChatSession } from "./useChatSession";
import { api } from "./api";
import {
  friendlyError,
  initialState,
  normalize,
  type Connection,
  type Settings,
  type State,
} from "./types";

type Page = "devices" | "messages" | "settings";
const platformNames: Record<string, string> = {
  linux: "Linux",
  darwin: "macOS",
  windows: "Windows",
};
export default function App() {
  const [state, setState] = useState<State>(initialState);
  const [ready, setReady] = useState(false);
  const [page, setPage] = useState<Page>("messages");
  const [localIP, setLocalIP] = useState("");
  const [filter, setFilter] = useState("");
  const chat = useChatSession(state.generation);
  const { selectedID, setSelectedID } = chat;
  const [menu, setMenu] = useState(false);
  const [address, setAddress] = useState("");
  const [manual, setManual] = useState(false);
  const [help, setHelp] = useState(false);
  const [searched, setSearched] = useState(false);
  const [busy, setBusy] = useState<Set<string>>(new Set());
  const [toast, setToast] = useState<{ text: string; error: boolean } | null>(
    null,
  );
  const [settings, setSettings] = useState<Settings>(initialState.settings);
  const [disconnectID, setDisconnectID] = useState("");
  const pendingConnection = useRef("");
  const connectionStatuses = useRef(new Map<string, string>());
  const connectionGeneration = useRef(state.generation);
  const [toastTarget, setToastTarget] = useState<Element | null>(null);
  useEffect(() => {
    setToastTarget(document.querySelector("dialog[open] .dialog-inner"));
  }, [page, manual, help, menu, disconnectID]);
  const lastError = useRef("");
  const generation = useRef(0);
  const notify = useCallback((text: string, error = false) => {
    if (text) setToast({ text, error });
  }, []);
  const receive = useCallback((value: State) => {
    const next = normalize(value);
    setState((previous) =>
      next.revision > previous.revision ? next : previous,
    );
    setReady(true);
  }, []);
  const refresh = useCallback(
    async () => receive(await api.snapshot()),
    [receive],
  );

  useEffect(() => {
    let active = true;
    const off = api.subscribe((value) => {
      if (active) receive(value);
    });
    api
      .initialize()
      .then((value) => {
        if (active) receive(value);
      })
      .catch((error) => {
        if (active) {
          setReady(true);
          notify(friendlyError(error), true);
        }
      });
    const timer = window.setInterval(() => {
      if (active)
        api
          .snapshot()
          .then((value) => {
            if (active) receive(value);
          })
          .catch(() => {});
    }, 2500);
    return () => {
      active = false;
      off();
      clearInterval(timer);
    };
  }, [receive, notify]);
  useEffect(() => {
    setSettings(state.settings);
  }, [
    state.settings.tcpAddress,
    state.settings.udpAddress,
    state.settings.broadcastAddress,
    state.settings.searchTimeout,
  ]);
  useEffect(() => {
    if (!state.interfaces.some((item) => item.IP === localIP))
      setLocalIP(state.interfaces[0]?.IP ?? "");
  }, [state.interfaces, localIP]);
  useEffect(() => {
    if (generation.current !== state.generation) {
      generation.current = state.generation;
      setSearched(false);
    }
  }, [state.generation]);
  useEffect(() => {
    if (state.error && state.error !== lastError.current)
      notify(friendlyError(state.error), true);
    lastError.current = state.error;
  }, [state.error, notify]);
  useEffect(() => {
    if (connectionGeneration.current !== state.generation) {
      connectionGeneration.current = state.generation;
      connectionStatuses.current.clear();
      pendingConnection.current = "";
    }
    for (const connection of state.connections) {
      const previous = connectionStatuses.current.get(connection.ID);
      if (
        previous &&
        previous !== "connected" &&
        connection.Status === "connected"
      ) {
        notify("Соединение установлено");
      }
      if (
        connection.ID === pendingConnection.current &&
        connection.Status === "connected"
      ) {
        pendingConnection.current = "";
        setManual(false);
      }
      connectionStatuses.current.set(connection.ID, connection.Status);
    }
  }, [state.connections, state.generation, notify]);
  useEffect(() => {
    if (!toast) return;
    const timer = setTimeout(() => setToast(null), 6500);
    return () => clearTimeout(timer);
  }, [toast]);
  const run = async <T,>(
    key: string,
    action: () => Promise<T>,
    success?: (value: T) => void,
  ) => {
    setBusy((previous) => new Set(previous).add(key));
    try {
      const result = await action();
      success?.(result);
    } catch (error) {
      notify(friendlyError(error), true);
    } finally {
      setBusy((previous) => {
        const next = new Set(previous);
        next.delete(key);
        return next;
      });
      await refresh().catch(() => {});
    }
  };
  const activeConnections = state.connections.filter(
    (item) => item.Status === "connected",
  );
  const selected = state.connections.find((item) => item.ID === selectedID);
  const openChat = (connection: Connection) => {
    setSelectedID(connection.ID);
    setPage("messages");
  };
  const discover = () => {
    setSearched(true);
    void run("search", () => api.discover(localIP));
  };
  const connect = (addr: string) =>
    void run(
      `connect:${addr}`,
      () => api.connect(addr),
      (connection) => {
        pendingConnection.current = connection.ID;
        openChat(connection);
        if (connection.Status === "connected") {
          pendingConnection.current = "";
          setManual(false);
        }
      },
    );
  const onlineText = !ready
    ? "Запускаемся…"
    : state.running
      ? "Готово к подключению"
      : "Сеть недоступна";
  const localName = state.hostname || "Это устройство";
  const networkChanged =
    settings.tcpAddress !== state.settings.tcpAddress ||
    settings.udpAddress !== state.settings.udpAddress ||
    settings.broadcastAddress !== state.settings.broadcastAddress ||
    settings.searchTimeout !== state.settings.searchTimeout;

  const deviceCard = (device: { Address: string; IP: string }) => {
    const connection = activeConnections.find(
      (item) => item.Address === device.Address,
    );
    const connecting =
      state.connecting.includes(device.Address) ||
      busy.has(`connect:${device.Address}`);
    return (
      <article className="device-card" key={device.Address}>
        <div className="device-top">
          <span className="device-icon">
            <Monitor size={27} strokeWidth={1.6} />
          </span>
          <span className="device-tag">
            <span className="status-dot" />В сети
          </span>
        </div>
        <h3>{device.IP}</h3>
        <p className="mono">{device.Address}</p>
        <div className="device-card-footer">
          <span>Устройство в вашей сети</span>
          {connection ? (
            <button
              className="text-button"
              onClick={() => openChat(connection)}
            >
              Открыть чат <ArrowRight size={15} />
            </button>
          ) : connecting ? (
            <button
              className="text-button"
              onClick={() =>
                void run(`cancel:${device.Address}`, () =>
                  api.cancelConnect(device.Address),
                )
              }
            >
              <Loader2 className="spin" size={15} /> Отмена
            </button>
          ) : (
            <button
              className="text-button"
              disabled={!state.running}
              onClick={() => connect(device.Address)}
            >
              Подключиться <ArrowUpRight size={17} />
            </button>
          )}
        </div>
      </article>
    );
  };

  const closeManual = () => {
    const pending = address.trim();
    if (state.connecting.includes(pending) || busy.has(`connect:${pending}`))
      void run("cancel-manual", () => api.cancelConnect(pending));
    setManual(false);
    pendingConnection.current = "";
  };

  return (
    <div className={`app-shell ${selectedID ? "chat-open" : ""}`}>
      <ConversationList
        connections={state.connections}
        messages={state.messages}
        selectedID={selectedID}
        seen={chat.seen}
        onSelect={setSelectedID}
        onNew={() => setPage("devices")}
        onMenu={() => setMenu(true)}
      >
        {state.requests.length > 0 && (
          <section className="request-stack" aria-label="Входящие подключения">
            {state.requests.map((request) => (
              <div className="request-banner" key={request.ID}>
                <span className="request-icon">
                  <ArrowDownLeft size={22} />
                </span>
                <div>
                  <strong>Новое устройство хочет подключиться</strong>
                  <p>{request.Address} · Разрешить обмен сообщениями?</p>
                </div>
                <div className="request-actions">
                  <button
                    className="button secondary compact"
                    disabled={busy.has(`request:${request.ID}`)}
                    onClick={() =>
                      void run(`request:${request.ID}`, () =>
                        api.reject(request.ID),
                      )
                    }
                  >
                    Отклонить
                  </button>
                  <button
                    className="button primary compact"
                    disabled={busy.has(`request:${request.ID}`)}
                    onClick={() =>
                      void run(
                        `request:${request.ID}`,
                        () => api.accept(request.ID),
                        () => {
                          setSelectedID(request.ID);
                          setPage("messages");
                        },
                      )
                    }
                  >
                    <Check size={15} />
                    Принять
                  </button>
                </div>
              </div>
            ))}
          </section>
        )}

        <div className="network-indicator">
          <span
            className={state.running ? "status-dot" : "status-dot offline"}
          />
          {onlineText}
          {ready && !state.running && (
            <button className="text-button" onClick={() => setPage("settings")}>
              Настроить
            </button>
          )}
        </div>
      </ConversationList>
      <main className="workspace">
        {selected ? (
          <ChatPanel
            key={`${state.generation}:${selected.ID}`}
            connection={selected}
            messages={state.messages.filter(
              (m) => m.connectionID === selected.ID,
            )}
            draft={chat.drafts[selected.ID] ?? ""}
            seen={chat.seen[selected.ID] ?? 0}
            positions={chat.positions}
            obscured={
              page !== "messages" || manual || help || menu || !!disconnectID
            }
            busy={busy.has(`send:${selected.ID}`)}
            onDraft={(text) => chat.setDraft(selected.ID, text)}
            onSeen={(id) => chat.markSeen(selected.ID, id)}
            onSend={(text) => {
              const id = selected.ID;
              void run(
                `send:${id}`,
                () => api.send(id, text),
                () => chat.clearSent(id, text),
              );
            }}
            onBack={() => setSelectedID("")}
            onDisconnect={() => setDisconnectID(selected.ID)}
          />
        ) : (
          <section className="chat-welcome">
            <div className="welcome-icon">
              <MessageCircle size={42} strokeWidth={1.4} />
            </div>
            <h2>Разговор начинается рядом</h2>
            <p>
              Выберите диалог слева или найдите
              <br />
              устройство в вашей локальной сети.
            </p>
            <button
              className="button primary"
              onClick={() => setPage("devices")}
            >
              <Plus size={18} />
              Найти собеседника
            </button>
            <span className="welcome-note">Без аккаунтов и облака</span>
          </section>
        )}
      </main>
      {menu && (
        <Dialog title="Local Sender" onClose={() => setMenu(false)}>
          <p className="dialog-description">
            {localName} · {platformNames[state.platform] ?? "Desktop"}
          </p>
          <nav className="app-menu" aria-label="Основная навигация">
            <button
              className="menu-item"
              onClick={() => {
                setMenu(false);
                setPage("settings");
              }}
            >
              <SlidersHorizontal size={20} />
              Настройки
            </button>
            <button
              className="menu-item"
              onClick={() => {
                setMenu(false);
                setPage("devices");
              }}
            >
              <Network size={20} />
              Устройства рядом
            </button>
            <button
              className="menu-item"
              onClick={() => {
                setMenu(false);
                setHelp(true);
              }}
            >
              <CircleHelp size={20} />
              Как это работает
            </button>
          </nav>
        </Dialog>
      )}
      {page === "devices" && (
        <Dialog title="Новый разговор" onClose={() => setPage("messages")}>
          <DiscoveryPanel
            state={state}
            localIP={localIP}
            setLocalIP={setLocalIP}
            filter={filter}
            setFilter={setFilter}
            searched={searched}
            busy={busy}
            onManual={() => {
              setPage("messages");
              setManual(true);
            }}
            discover={discover}
            cancelSearch={() => void run("cancel-search", api.cancelSearch)}
            deviceCard={deviceCard}
          />
        </Dialog>
      )}
      {page === "settings" && (
        <Dialog title="Настройки" onClose={() => setPage("messages")}>
          <SettingsPanel
            settings={settings}
            setSettings={setSettings}
            networkChanged={networkChanged}
            saving={busy.has("settings")}
            platform={platformNames[state.platform] ?? "Desktop"}
            onSave={(event) => {
              event.preventDefault();
              void run(
                "settings",
                () => api.saveSettings(settings),
                () => notify("Настройки сохранены"),
              );
            }}
          />
        </Dialog>
      )}
      {manual && (
        <Dialog title="Подключиться по адресу" onClose={closeManual}>
          <div className="dialog-symbol">
            <Monitor size={29} strokeWidth={1.5} />
          </div>
          <p className="dialog-description">
            Введите IP-адрес и TCP-порт устройства.
            <br />
            Собеседник получит запрос на подключение.
          </p>
          <form
            onSubmit={(event) => {
              event.preventDefault();
              connect(address.trim());
            }}
          >
            <label className="field-label">
              Адрес устройства
              <input
                autoFocus
                required
                aria-label="Адрес устройства"
                placeholder="192.168.1.20:8080"
                value={address}
                onChange={(event) => setAddress(event.target.value)}
                disabled={state.connecting.includes(address.trim())}
              />
            </label>
            {state.connecting.includes(address.trim()) && (
              <p className="waiting-label">
                <Loader2 size={16} className="spin" />
                Ожидаем решения собеседника…
              </p>
            )}
            <div className="dialog-buttons">
              <button
                type="button"
                className="button secondary"
                onClick={closeManual}
              >
                Отмена
              </button>
              <button
                type="submit"
                className="button primary"
                disabled={
                  !address.trim() ||
                  state.connecting.includes(address.trim()) ||
                  busy.has(`connect:${address.trim()}`)
                }
              >
                {busy.has(`connect:${address.trim()}`) ? (
                  <Loader2 size={17} className="spin" />
                ) : (
                  <ArrowRight size={17} />
                )}
                Подключиться
              </button>
            </div>
          </form>
        </Dialog>
      )}
      {disconnectID && (
        <Dialog
          title="Завершить подключение?"
          onClose={() => setDisconnectID("")}
        >
          <p className="dialog-description">
            Обмен сообщениями с этим устройством завершится. Переписка останется
            доступна до перезапуска сети или приложения.
          </p>
          <div className="dialog-buttons">
            <button
              className="button secondary"
              onClick={() => setDisconnectID("")}
            >
              Оставить
            </button>
            <button
              className="button danger"
              disabled={busy.has("disconnect")}
              onClick={() =>
                void run(
                  "disconnect",
                  () => api.disconnect(disconnectID),
                  () => setDisconnectID(""),
                )
              }
            >
              Отключить
            </button>
          </div>
        </Dialog>
      )}
      {help && (
        <Dialog title="Всего три шага" onClose={() => setHelp(false)}>
          <div className="help-steps">
            {[
              {
                Icon: Wifi,
                title: "Одна сеть",
                text: "Подключите устройства к одному Wi-Fi или локальной сети.",
              },
              {
                Icon: Search,
                title: "Найдите друг друга",
                text: "Запустите Local Sender на обоих устройствах и нажмите «Найти устройства».",
              },
              {
                Icon: MessageCircle,
                title: "Начните разговор",
                text: "Подключитесь, дождитесь подтверждения и отправьте первое сообщение.",
              },
            ].map(({ Icon, title, text }, index) => (
              <div className="help-step" key={title}>
                <span>
                  <Icon size={20} />
                </span>
                <div>
                  <small>ШАГ 0{index + 1}</small>
                  <h3>{title}</h3>
                  <p>{text}</p>
                </div>
              </div>
            ))}
          </div>
          <p className="help-footnote">
            Автопоиск может быть ограничен настройками сети или брандмауэром. В
            таком случае подключитесь по IP-адресу.
          </p>
        </Dialog>
      )}
      {createPortal(
        <div className="toast-region" aria-live="polite">
          {toast && (
            <div
              className={toast.error ? "toast error" : "toast"}
              role={toast.error ? "alert" : "status"}
            >
              {toast.error ? <CircleHelp size={20} /> : <Check size={20} />}
              <span>{toast.text}</span>
              <button
                className="icon-button"
                onClick={() => setToast(null)}
                aria-label="Закрыть уведомление"
              >
                <X size={17} />
              </button>
            </div>
          )}
        </div>,
        toastTarget ?? document.body,
      )}
    </div>
  );
}
