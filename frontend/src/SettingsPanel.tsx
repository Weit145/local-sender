import type { Dispatch, SetStateAction, FormEvent } from "react";
import { Check, CircleHelp, Loader2, Network, Radio } from "lucide-react";
import type { Settings } from "./types";
export function SettingsPanel({
  settings,
  setSettings,
  networkChanged,
  saving,
  platform,
  onSave,
}: {
  settings: Settings;
  setSettings: Dispatch<SetStateAction<Settings>>;
  networkChanged: boolean;
  saving: boolean;
  platform: string;
  onSave: (event: FormEvent) => void;
}) {
  return (
    <div className="page settings-page">
      <div className="page-heading">
        <div>
          <p>Сетевые параметры этого устройства.</p>
        </div>
      </div>
      <form onSubmit={onSave}>
        <section className="settings-card">
          <div className="settings-section-title">
            <span className="settings-section-icon">
              <Network size={21} />
            </span>
            <div>
              <h2>Сетевое подключение</h2>
              <p>Параметры обнаружения устройств и обмена сообщениями.</p>
            </div>
          </div>
          <div className="settings-fields">
            <label>
              Адрес TCP
              <input
                required
                value={settings.tcpAddress}
                onChange={(event) =>
                  setSettings({
                    ...settings,
                    tcpAddress: event.target.value,
                  })
                }
                placeholder=":8080"
              />
              <small>Адрес и порт для входящих подключений.</small>
            </label>
            <label>
              Адрес UDP
              <input
                required
                value={settings.udpAddress}
                onChange={(event) =>
                  setSettings({
                    ...settings,
                    udpAddress: event.target.value,
                  })
                }
                placeholder=":9999"
              />
              <small>Порт ответов на поиск устройств.</small>
            </label>
            <label>
              Адрес поиска
              <input
                required
                value={settings.broadcastAddress}
                onChange={(event) =>
                  setSettings({
                    ...settings,
                    broadcastAddress: event.target.value,
                  })
                }
                placeholder="255.255.255.255:9999"
              />
              <small>
                Широковещательный адрес или адрес конкретного устройства. Для
                второго окна на этом же компьютере укажите UDP-порт другого
                экземпляра.
              </small>
            </label>
            <label>
              Время поиска, секунды
              <input
                required
                type="number"
                min="1"
                max="60"
                value={settings.searchTimeout}
                onChange={(event) =>
                  setSettings({
                    ...settings,
                    searchTimeout: Number(event.target.value),
                  })
                }
              />
              <small>Сколько ждать ответы устройств: от 1 до 60 секунд.</small>
            </label>
          </div>
          {networkChanged && (
            <div className="settings-warning">
              <CircleHelp size={17} />
              <span>
                Применение сетевых настроек завершит текущие подключения и
                очистит историю сообщений.
              </span>
            </div>
          )}
        </section>
        <div className="settings-save">
          <span>Настройки сохраняются на этом устройстве.</span>
          <button className="button primary" type="submit" disabled={saving}>
            {saving ? (
              <Loader2 className="spin" size={17} />
            ) : (
              <Check size={17} />
            )}
            Сохранить настройки
          </button>
        </div>
        <section className="about-card">
          <span className="brand-mark small">
            <Radio size={21} />
          </span>
          <div>
            <strong>
              Local Sender <span>0.1.0</span>
            </strong>
            <p>Устройства рядом. Сообщения напрямую.</p>
          </div>
          <span className="about-platform">{platform}</span>
        </section>
      </form>
    </div>
  );
}
