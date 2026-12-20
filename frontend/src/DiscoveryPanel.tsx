import type { ReactNode } from "react";
import { Wifi } from "lucide-react";
import type { Device, State } from "./types";
export function DiscoveryPanel({
  state,
  localIP,
  setLocalIP,
  searched,
  busy,
  deviceCard,
}: {
  state: State;
  localIP: string;
  setLocalIP: (ip: string) => void;
  searched: boolean;
  busy: Set<string>;
  deviceCard: (device: Device) => ReactNode;
}) {
  return (
    <section className="discovery-section" aria-label="Поиск устройств">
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
        </div>
      </div>
      {state.searching && (
        <div className="search-progress" role="status">
          <span />
          Ищем устройства в вашей сети…
        </div>
      )}
      {state.devices.length > 0 ? (
        <div className="device-grid">{state.devices.map(deviceCard)}</div>
      ) : (
        <p className="discovery-empty">
          {state.searching
            ? "Ищем устройства…"
            : searched
              ? "Устройства не найдены."
              : "Нажмите +, чтобы найти устройства"}
        </p>
      )}
    </section>
  );
}
