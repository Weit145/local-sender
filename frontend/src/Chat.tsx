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
  Download,
  ExternalLink,
  FileText,
  Loader2,
  MessageCircle,
  Monitor,
  MoreVertical,
  Paperclip,
  Send,
} from "lucide-react";
import { formatFileSize, type Connection, type Message } from "./types";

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
const avatarTone = (address: string) => {
  let hash = 0;
  for (const char of address) hash = (hash * 31 + char.charCodeAt(0)) >>> 0;
  return hash % 6;
};
export function ConnectionList({
  connections,
  messages,
  selectedID,
  seen,
  onSelect,
}: {
  connections: Connection[];
  messages: Message[];
  selectedID: string;
  seen: Record<string, number>;
  onSelect: (id: string) => void;
}) {
  const last = new Map<string, Message>();
  const unreadCounts = new Map<string, number>();
  for (const message of messages) {
    const id = message.connectionID;
    last.set(id, message);
    if (!message.outgoing && message.id > (seen[id] ?? 0))
      unreadCounts.set(id, (unreadCounts.get(id) ?? 0) + 1);
  }
  const chats = connections
    .map((connection, index) => ({
      connection,
      index,
      last: last.get(connection.ID),
    }))
    .sort(
      (a, b) => (b.last?.id ?? -1) - (a.last?.id ?? -1) || b.index - a.index,
    );
  if (!chats.length) return null;
  return (
    <div className="connection-list">
      {chats.map(({ connection, last }) => {
        const unread = unreadCounts.get(connection.ID) ?? 0;
        return (
          <button
            key={connection.ID}
            className={`conversation ${selectedID === connection.ID ? "selected" : ""}`}
            aria-pressed={selectedID === connection.ID}
            aria-label={`Диалог ${connection.Address}`}
            onClick={() => onSelect(connection.ID)}
          >
            <span
              className={`conversation-avatar tone-${avatarTone(connection.Address)}`}
            >
              <Monitor size={22} />
              <i
                className={`status-dot ${connection.Status === "connected" ? "" : "offline"}`}
              />
            </span>
            <span className="conversation-body">
              <strong className="mono" title={connection.Address}>
                {connection.Address}
              </strong>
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
      })}
    </div>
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
  attaching,
  saving,
  opening,
  onDraft,
  onSeen,
  onSend,
  onAttach,
  onSave,
  onOpen,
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
  attaching: boolean;
  saving: (id: number) => boolean;
  opening: (id: number) => boolean;
  onDraft: (text: string) => void;
  onSeen: (id: number) => void;
  onSend: (text: string) => void;
  onAttach: () => void;
  onSave: (id: number) => void;
  onOpen: (id: number) => void;
  onBack: () => void;
  onDisconnect: () => void;
}) {
  const history = useRef<HTMLDivElement>(null);
  const composer = useRef<HTMLTextAreaElement>(null);
  const atBottom = useRef(true);
  function resizeComposer() {
    const field = composer.current;
    if (!field) return;
    field.style.height = "auto";
    field.style.height = `${field.scrollHeight + 2}px`;
  }
  useLayoutEffect(() => {
    resizeComposer();
    const root = history.current;
    if (root && atBottom.current) root.scrollTop = root.scrollHeight;
  }, [draft]);
  useEffect(() => {
    if (!obscured) composer.current?.focus({ preventScroll: true });
  }, [obscured]);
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
      resizeComposer();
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
      <header className="chat-header" onClick={onBack}>
        <button
          className="icon-button mobile-back"
          aria-label="Назад"
          onClick={(e) => {
            e.stopPropagation();
            onBack();
          }}
        >
          <ArrowLeft size={22} />
        </button>
        <span
          className={`conversation-avatar tone-${avatarTone(connection.Address)}`}
        >
          <Monitor size={21} />
        </span>
        <div className="chat-heading">
          <h2 className="mono" title={connection.Address}>
            {connection.Address}
          </h2>
          <p>
            <span
              className={`status-dot ${connection.Status === "connected" ? "" : "offline"}`}
            />
            {statusNames[connection.Status]}
          </p>
        </div>
        <details
          className="chat-menu"
          onClick={(e) => e.stopPropagation()}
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
          {messages.map((message) => {
            const fileName = message.fileName ?? "";
            const file = fileName !== "";
            const openable = message.fileAvailable === true;
            const savingFile = saving(message.id);
            const openingFile = opening(message.id);
            return (
              <div
                className={`message-row ${message.outgoing ? "outgoing" : ""}`}
                key={message.id}
                data-message-id={message.id}
                data-incoming={!message.outgoing ? message.id : undefined}
              >
                <div className={`message-bubble${file ? " file-bubble" : ""}`}>
                  {file ? (
                    <div className="file-message">
                      <span className="file-icon">
                        <FileText size={19} aria-hidden="true" />
                      </span>
                      <span className="file-info">
                        {openable ? (
                          <button
                            type="button"
                            className="file-name"
                            title={`Открыть файл ${fileName}`}
                            disabled={openingFile}
                            onClick={() => onOpen(message.id)}
                          >
                            <strong title={fileName}>{fileName}</strong>
                          </button>
                        ) : (
                          <strong title={fileName}>{fileName}</strong>
                        )}
                        <small>{formatFileSize(message.fileSize ?? 0)}</small>
                      </span>
                      {openable ? (
                        <button
                          type="button"
                          className="file-save"
                          aria-label={`Открыть файл ${fileName}`}
                          disabled={openingFile}
                          onClick={() => onOpen(message.id)}
                        >
                          {openingFile ? (
                            <Loader2 size={14} className="spin" />
                          ) : (
                            <ExternalLink size={14} aria-hidden="true" />
                          )}
                          Открыть
                        </button>
                      ) : (
                        !message.outgoing && (
                          <button
                            type="button"
                            className="file-save"
                            aria-label={`Сохранить файл ${fileName}`}
                            disabled={savingFile}
                            onClick={() => onSave(message.id)}
                          >
                            {savingFile ? (
                              <Loader2 size={14} className="spin" />
                            ) : (
                              <Download size={14} aria-hidden="true" />
                            )}
                            Сохранить
                          </button>
                        )
                      )}
                    </div>
                  ) : (
                    <p>{message.text}</p>
                  )}
                  <span className="message-meta">
                    <time>{timeLabel(message.time)}</time>
                    {message.outgoing && (
                      <Check
                        size={13}
                        aria-label="Передано сетевому писателю"
                      />
                    )}
                  </span>
                </div>
              </div>
            );
          })}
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
            onSend(draft);
        }}
      >
        <button
          type="button"
          className="attach-button"
          aria-label="Прикрепить файл (до 10 МиБ)"
          title="Прикрепить файл до 10 МиБ"
          disabled={attaching || connection.Status !== "connected"}
          onClick={onAttach}
        >
          {attaching ? (
            <Loader2 size={20} className="spin" />
          ) : (
            <Paperclip size={20} aria-hidden="true" />
          )}
        </button>
        <textarea
          ref={composer}
          rows={1}
          title="Enter — отправить, Shift+Enter — новая строка"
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
          onKeyDown={(e) => {
            if (
              e.key === "Enter" &&
              !e.shiftKey &&
              !e.nativeEvent.isComposing
            ) {
              e.preventDefault();
              if (!e.repeat) e.currentTarget.form?.requestSubmit();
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
    </section>
  );
}
