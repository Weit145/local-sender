import type { ReactNode } from "react";
import {
  ArrowRight,
  ChevronDown,
  Loader2,
  Plus,
  Radio,
  Search,
  Wifi,
} from "lucide-react";
import type { Device, State } from "./types";
export function DiscoveryPanel({
  state,
  localIP,
  setLocalIP,
  filter,
  setFilter,
  searched,
  busy,
  onManual,
  discover,
  cancelSearch,
  deviceCard,
}: {
  state: State;
  localIP: string;
  setLocalIP: (ip: string) => void;
  filter: string;
  setFilter: (filter: string) => void;
  searched: boolean;
  busy: Set<string>;
  onManual: () => void;
  discover: () => void;
  cancelSearch: () => void;
  deviceCard: (device: Device) => ReactNode;
}) {
  return (
    <div className="page devices-page">
      <div className="page-heading">
        <div>
          <h3>Устройства рядом</h3>
          <p>Поиск и прямое подключение в вашей сети.</p>
        </div>
        <button
          className="button secondary"
          onClick={onManual}
          disabled={!state.running}
        >
          <Plus size={17} />
          По IP-адресу
        </button>
      </div>
      <section className="discovery-section" aria-label="Поиск устройств">
        <div className="section-title">
          <h2>
            Доступные устройства{" "}
            <span className="count-pill">{state.devices.length}</span>
          </h2>
          <span className="section-caption">В одной сети с вами</span>
        </div>
        <div className="discovery-toolbar">
          <div className="interface-picker">
            <Wifi size={17} />
            <select
              aria-label="Сетевой интерфейс"
              value={localIP}
              onChange={(event) => setLocalIP(event.target.value)}
              disabled={state.searching}
            >
              {state.interfaces.length === 0 && (
                <option value="">Нет доступных интерфейсов</option>
              )}
              {state.interfaces.map((item) => (
                <option value={item.IP} key={`${item.Name}-${item.IP}`}>
                  {item.Name} · {item.IP}
                </option>
              ))}
            </select>
            <ChevronDown size={14} />
          </div>
          <div className="search-field">
            <Search size={16} />
            <input
              aria-label="Фильтр устройств"
              placeholder="Найти по адресу…"
              value={filter}
              onChange={(event) => setFilter(event.target.value)}
            />
          </div>
          <button
            className="button primary search-button"
            disabled={
              !state.running ||
              !localIP ||
              (busy.has("search") && !state.searching)
            }
            onClick={() => (state.searching ? cancelSearch() : discover())}
          >
            {state.searching ? (
              <>
                <Loader2 size={17} className="spin" />
                Остановить поиск
              </>
            ) : (
              <>
                <Radio size={17} />
                Найти устройства
              </>
            )}
          </button>
        </div>
        {state.searching && (
          <div className="search-progress" role="status">
            <span />
            Ищем устройства в вашей сети…
          </div>
        )}
        {state.devices.length > 0 ? (
          <div className="device-grid">
            {state.devices
              .filter((device) => device.Address.includes(filter))
              .map(deviceCard)}
            {state.devices.every(
              (device) => !device.Address.includes(filter),
            ) && (
              <div className="filter-empty">
                По этому адресу ничего не найдено.
              </div>
            )}
          </div>
        ) : (
          <div className="empty-discovery">
            <div
              className={
                state.searching
                  ? "empty-illustration searching"
                  : "empty-illustration"
              }
              aria-hidden="true"
            >
              <Radio size={30} strokeWidth={1.4} />
            </div>
            <h3>
              {state.searching
                ? "Знакомимся с вашей сетью"
                : searched
                  ? "Пока никого не нашли"
                  : "Ожидание поиска"}
            </h3>
            <p>
              {searched
                ? "Убедитесь, что Local Sender открыт на другом устройстве\nи вы подключены к одной сети."
                : "Откройте Local Sender на другом устройстве\nи запустите поиск в выбранной сети."}
            </p>
            {!state.searching && (
              <button
                className="text-button"
                disabled={!state.running || !localIP}
                onClick={discover}
              >
                Начать поиск <ArrowRight size={16} />
              </button>
            )}
          </div>
        )}
      </section>
    </div>
  );
}
