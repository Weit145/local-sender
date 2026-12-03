import {
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
  type RefObject,
} from "react";
import {
  ArrowDown,
  ArrowLeft,
  Check,
  Loader2,
  Menu,
  MessageCircle,
  Monitor,
  MoreVertical,
  Plus,
  Search,
  Send,
  X,
} from "lucide-react";
import { host, type Connection, type Message } from "./types";

export const statusNames = {
  connecting: "Подключаемся",
  awaiting_approval: "Ожидает решения",
  connected: "На связи",
  disconnected: "Отключено",
};
const timeLabel = (time: string) =>
  new Date(time).toLocaleTimeString("ru-RU", {
    hour: "2-digit",
    minute: "2-digit",
  });
export function ConversationList({
  connections,
  messages,
  selectedID,
  seen,
  onSelect,
  onNew,
  onMenu,
  children,
}: {
  connections: Connection[];
  messages: Message[];
  selectedID: string;
  seen: Record<string, number>;
  onSelect: (id: string) => void;
  onNew: () => void;
  onMenu: () => void;
  children: React.ReactNode;
}) {
  const [query, setQuery] = useState("");
  const last = new Map<string, Message>();
  for (const message of messages) last.set(message.connectionID, message);
  const chats = connections
    .map((connection, index) => ({
      connection,
      index,
      last: last.get(connection.ID),
    }))
    .sort(
      (a, b) => (b.last?.id ?? -1) - (a.last?.id ?? -1) || b.index - a.index,
    )
    .filter(({ connection, last }) =>
      `${connection.Address} ${last?.text ?? ""}`
        .toLocaleLowerCase()
        .includes(query.toLocaleLowerCase().trim()),
    );
  return (
    <aside className="conversation-list" aria-label="Диалоги">
      <header className="list-header">
        <button
          className="icon-button"
          aria-label="Открыть меню"
          onClick={onMenu}
        >
          <Menu size={22} />
        </button>
        <h1>
          <img
            className="brand-icon"
            src="/app-icon.svg"
            alt=""
            aria-hidden="true"
          />
          Local Sender
        </h1>
        <span className="brand-dot" />
      </header>
      <div className="search-field">
        <Search size={18} />
        <input
          aria-label="Поиск диалогов"
          placeholder="Поиск диалогов"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
        />
        {query && (
          <button
            className="icon-button"
            aria-label="Очистить поиск"
            onClick={() => setQuery("")}
          >
            <X size={16} />
          </button>
        )}
      </div>
      <button className="button new-chat" onClick={onNew}>
        <Plus size={19} />
        Новый разговор
      </button>
      {children}
      <div className="conversation-scroll">
        {!connections.length ? (
          <div className="list-empty">
            <MessageCircle size={30} />
            <h2>Ваши разговоры</h2>
            <p>
              Найдите устройство рядом,
              <br />
              чтобы начать общение.
            </p>
          </div>
        ) : !chats.length ? (
          <div className="list-empty">
            <Search size={26} />
            <h2>Ничего не найдено</h2>
            <p>Попробуйте другой адрес или текст.</p>
            <button className="text-button" onClick={() => setQuery("")}>
              Очистить поиск
            </button>
          </div>
        ) : (
          chats.map(({ connection, last }) => {
            const unread = messages.filter(
              (m) =>
                m.connectionID === connection.ID &&
                !m.outgoing &&
                m.id > (seen[connection.ID] ?? 0),
            ).length;
            return (
              <button
                key={connection.ID}
                className={`conversation ${selectedID === connection.ID ? "selected" : ""}`}
                aria-pressed={selectedID === connection.ID}
                aria-label={`Диалог ${connection.Address}`}
                onClick={() => onSelect(connection.ID)}
              >
                <span className="conversation-avatar">
                  <Monitor size={23} />
                  <i
                    className={`status-dot ${connection.Status === "connected" ? "" : "offline"}`}
                  />
                </span>
                <span className="conversation-body">
                  <strong>{host(connection.Address)}</strong>
                  <small>
                    {last
                      ? `${last.outgoing ? "Вы: " : ""}${last.text}`
                      : statusNames[connection.Status]}
                  </small>
                  <span className="connection-state">
                    {statusNames[connection.Status]}
                  </span>
                </span>
                <span className="conversation-meta">
                  {last && <time>{timeLabel(last.time)}</time>}
                  {unread > 0 && (
                    <span
                      className="unread-pill"
                      aria-label={`${unread} непрочитанных`}
                    >
                      {unread}
                    </span>
                  )}
                </span>
              </button>
            );
          })
        )}
      </div>
      <footer className="list-footer">В одной сети. На прямой связи.</footer>
    </aside>
  );
}

export function ChatPanel({
  connection,
  messages,
  draft,
  seen,
  positions,
  obscured,
  busy,
  onDraft,
  onSeen,
  onSend,
  onBack,
  onDisconnect,
}: {
  connection: Connection;
  messages: Message[];
  draft: string;
  seen: number;
  positions: RefObject<Record<string, { top: number; bottom: boolean }>>;
  obscured: boolean;
  busy: boolean;
  onDraft: (text: string) => void;
  onSeen: (id: number) => void;
  onSend: (text: string) => void;
  onBack: () => void;
  onDisconnect: () => void;
}) {
  const history = useRef<HTMLDivElement>(null);
  const composer = useRef<HTMLInputElement>(null);
  useEffect(() => {
    if (!obscured) composer.current?.focus({ preventScroll: true });
  }, [obscured]);
  const atBottom = useRef(true);
  const [away, setAway] = useState(false);
  const [menu, setMenu] = useState(false);
  const unread = messages.filter((m) => !m.outgoing && m.id > seen).length;
  const markVisible = useRef(() => {});
  markVisible.current = () => {
    const root = history.current;
    if (
      !root ||
      obscured ||
      document.visibilityState !== "visible" ||
      !document.hasFocus()
    )
      return;
    const bounds = root.getBoundingClientRect();
    let latest = 0;
    root.querySelectorAll<HTMLElement>("[data-incoming]").forEach((row) => {
      const rect = row.getBoundingClientRect();
      if (rect.bottom > bounds.top && rect.top < bounds.bottom)
        latest = Math.max(latest, Number(row.dataset.incoming));
    });
    if (latest) onSeen(latest);
  };
  useLayoutEffect(() => {
    const root = history.current;
    if (!root) return;
    const saved = positions.current[connection.ID];
    if (saved) root.scrollTop = saved.bottom ? root.scrollHeight : saved.top;
    else {
      const firstUnread = messages.find((m) => !m.outgoing && m.id > seen);
      const row =
        firstUnread &&
        root.querySelector<HTMLElement>(
          `[data-message-id="${firstUnread.id}"]`,
        );
      root.scrollTop = row ? row.offsetTop - root.offsetTop : root.scrollHeight;
    }
    atBottom.current =
      root.scrollHeight - root.scrollTop - root.clientHeight <= 80;
    setAway(!atBottom.current);
    return () => {
      positions.current[connection.ID] = {
        top: root.scrollTop,
        bottom: atBottom.current,
      };
    };
  }, [connection.ID, positions]);
  useLayoutEffect(() => {
    const root = history.current;
    if (!root) return;
    if (atBottom.current) root.scrollTop = root.scrollHeight;
    const frame = requestAnimationFrame(() => markVisible.current());
    return () => cancelAnimationFrame(frame);
  }, [messages.length, messages.at(-1)?.id, obscured]);
  useEffect(() => {
    const update = () => markVisible.current();
    const resize = () => {
      const root = history.current;
      if (!root) return;
      if (atBottom.current) root.scrollTop = root.scrollHeight;
      atBottom.current =
        root.scrollHeight - root.scrollTop - root.clientHeight <= 80;
      setAway(!atBottom.current);
      markVisible.current();
    };
    window.addEventListener("focus", update);
    window.addEventListener("resize", resize);
    document.addEventListener("visibilitychange", update);
    return () => {
      window.removeEventListener("focus", update);
      window.removeEventListener("resize", resize);
      document.removeEventListener("visibilitychange", update);
    };
  }, []);
  const scroll = () => {
    const root = history.current!;
    atBottom.current =
      root.scrollHeight - root.scrollTop - root.clientHeight <= 80;
    positions.current[connection.ID] = {
      top: root.scrollTop,
      bottom: atBottom.current,
    };
    setAway(!atBottom.current);
    markVisible.current();
  };
  return (
    <section className="chat-panel" aria-label={`Чат с ${connection.Address}`}>
      <header className="chat-header">
        <button
          className="icon-button mobile-back"
          aria-label="Назад к диалогам"
          onClick={onBack}
        >
          <ArrowLeft size={22} />
        </button>
        <span className="conversation-avatar">
          <Monitor size={23} />
        </span>
        <div className="chat-heading">
          <h2>{host(connection.Address)}</h2>
          <p>
            <span
              className={`status-dot ${connection.Status === "connected" ? "" : "offline"}`}
            />
            {statusNames[connection.Status]}{" "}
            <span className="address-port">· {connection.Address}</span>
          </p>
        </div>
        <details
          className="chat-menu"
          onKeyDown={(e) => {
            if (e.key === "Escape") {
              setMenu(false);
              e.currentTarget.querySelector("summary")?.focus();
            }
          }}
          open={menu}
          onToggle={(e) => setMenu(e.currentTarget.open)}
        >
          <summary aria-label="Меню чата">
            <MoreVertical size={22} />
          </summary>
          <button
            className="menu-item"
            aria-label="Отключить устройство"
            disabled={connection.Status === "disconnected"}
            onClick={() => {
              setMenu(false);
              onDisconnect();
            }}
          >
            Отключить устройство
          </button>
        </details>
      </header>
      <div className="history-wrap">
        <div
          ref={history}
          className="message-history"
          aria-label="История сообщений"
          onScroll={scroll}
        >
          <div className="chat-date">Текущий сеанс</div>
          {!messages.length && (
            <div className="first-message">
              <MessageCircle size={36} />
              <h3>Начните с «Привет»</h3>
              <p>
                Сообщения передаются напрямую
                <br />
                между вашими устройствами.
              </p>
            </div>
          )}
          {messages.map((message) => (
            <div
              className={`message-row ${message.outgoing ? "outgoing" : ""}`}
              key={message.id}
              data-message-id={message.id}
              data-incoming={!message.outgoing ? message.id : undefined}
            >
              <div className="message-bubble">
                <p>{message.text}</p>
                <span className="message-meta">
                  <time>{timeLabel(message.time)}</time>
                  {message.outgoing && (
                    <Check size={13} aria-label="Передано сетевому писателю" />
                  )}
                </span>
              </div>
            </div>
          ))}
        </div>
        {away && (
          <button
            className="jump-bottom"
            aria-label="К последним сообщениям"
            onClick={() => {
              history.current!.scrollTop = history.current!.scrollHeight;
              scroll();
            }}
          >
            <ArrowDown size={20} />
            {unread > 0 && <span>{unread}</span>}
          </button>
        )}
      </div>
      <form
        className="composer"
        onSubmit={(e) => {
          e.preventDefault();
          if (draft.trim() && !busy && connection.Status === "connected")
            onSend(draft.trim());
        }}
      >
        <input
          ref={composer}
          aria-label="Сообщение"
          placeholder={
            connection.Status === "connected"
              ? "Напишите сообщение…"
              : "Соединение завершено"
          }
          value={draft}
          maxLength={16000}
          disabled={connection.Status !== "connected"}
          onChange={(e) => onDraft(e.target.value)}
          onPaste={(e) => {
            const text = e.clipboardData.getData("text");
            if (/[\r\n]/.test(text)) {
              e.preventDefault();
              const input = e.currentTarget;
              const start = input.selectionStart ?? draft.length;
              const end = input.selectionEnd ?? start;
              const value = (
                draft.slice(0, start) +
                text.replace(/[\r\n]+/g, " ") +
                draft.slice(end)
              ).slice(0, 16000);
              onDraft(value);
            }
          }}
        />
        <button
          className="send-button"
          aria-label="Отправить сообщение"
          disabled={!draft.trim() || busy || connection.Status !== "connected"}
        >
          {busy ? <Loader2 size={21} className="spin" /> : <Send size={21} />}
        </button>
      </form>
      <p className="session-note">
        История доступна до перезапуска приложения или сети
      </p>
    </section>
  );
}
