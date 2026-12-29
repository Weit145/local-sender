import type { ReactNode } from "react";
import { Loader2, Plus, Wifi } from "lucide-react";
import type { Device, State } from "./types";
export function DiscoveryPanel({
  state,
  localIP,
  setLocalIP,
  searched,
  canSearch,
  onSearch,
  onManual,
  deviceCard,
}: {
  state: State;
  localIP: string;
  setLocalIP: (ip: string) => void;
  searched: boolean;
  canSearch: boolean;
  onSearch: () => void;
  onManual: () => void;
  deviceCard: (device: Device) => ReactNode;
}) {
  return (
    <section className="discovery-section" aria-label="Поиск устройств">
      <div className="discovery-toolbar">
        <h2>Локальная сеть</h2>
        <div className="interface-picker">
          <Wifi size={18} aria-hidden="true" />
          <select
            className="mono"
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
        </div>
        <div className="discovery-actions">
          <button
            className="button primary"
            disabled={!state.searching && !canSearch}
            onClick={onSearch}
          >
            {state.searching ? (
              <>
                <Loader2 size={16} className="spin" />
                Остановить поиск
              </>
            ) : (
              "Найти устройства"
            )}
          </button>
          <button className="button secondary" onClick={onManual}>
            <Plus size={16} aria-hidden="true" />
            По IP-адресу
          </button>
        </div>
      </div>
      {state.searching && (
        <div className="search-progress" role="status">
          Ищем устройства в вашей сети…
        </div>
      )}
      {state.devices.length > 0 && (
        <div className="device-grid">{state.devices.map(deviceCard)}</div>
      )}
      {!state.searching && searched && !state.devices.length && (
        <p className="discovery-empty" role="status">
          Устройства не найдены. Проверьте, что оба устройства в одной сети и на
          них открыт Local Sender.
        </p>
      )}
    </section>
  );
}
