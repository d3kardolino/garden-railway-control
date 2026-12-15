import { useEffect, useState } from "react";
import { api } from "../lib/api";
import { busClient, useAppState } from "../lib/bus";
import type { Connection, PortInfo } from "../lib/types";

function Row({ label, hint, children }: { label: string; hint?: string; children: React.ReactNode }) {
  return (
    <div className="card-row flex-wrap">
      <span className="min-w-28 shrink-0">
        <span className="block text-sm font-semibold">{label}</span>
        {hint && <span className="block text-xs leading-snug text-black/50">{hint}</span>}
      </span>
      <span className="ml-auto flex min-w-48 flex-1 justify-end gap-2">{children}</span>
    </div>
  );
}

const hex = (n: number) => n.toString(16).toUpperCase().padStart(2, "0");

/** Every connect sends 10 <random> 00; a genuine 55060 answers with a value
 *  computed from it. Measured at the layout on 13 December 2026. */
function Authenticity() {
  const { device, status } = useAppState();
  const auth = device?.auth ?? "";

  let text = "Noch nicht geprüft.";
  let tone = "";
  if (auth === "pending") {
    text = `Herausforderung ${hex(device!.challenge)} gesendet, warte auf Antwort …`;
  } else if (auth === "ok") {
    text = `Echtes LGB 55060: Antwort ${hex(device!.answer)} auf ${hex(device!.challenge)} stimmt.`;
    tone = "text-green-700";
  } else if (auth === "wrong") {
    text = `Antwort ${hex(device!.answer)} auf ${hex(device!.challenge)} ist falsch, erwartet war ${hex(device!.expected)}.`;
    tone = "font-semibold text-lgb-red";
  }

  return (
    <div className="card-row">
      <span className="text-sm text-black/55">Echtheitsprüfung</span>
      <span className={`ml-auto text-right text-sm ${status?.connected ? tone : "text-black/40"}`}>{text}</span>
    </div>
  );
}

/** The interface keeps a value in its 0x15 register and reports it on every
 *  connect. It was once taken for the bus ID the lock depends on; measured at
 *  the layout on 14 December 2026, the lock holds with the register empty
 *  (FF FF) just as with 3. What it is for is unknown. It stays visible and
 *  writable here, but nothing depends on it. */
function DeviceID() {
  const { device } = useAppState();
  const [id, setId] = useState(3);

  const state = !device?.known
    ? "Das Interface hat sich noch nicht gemeldet."
    : device.set
      ? `Das Interface meldet den Wert ${device.id}.`
      : "Das Interface meldet: leer (FF FF).";

  return (
    <section>
      <h2 className="section-title">Speicher 0x15 des Interfaces (Funktion unklar)</h2>
      <div className="card">
        <div className="card-row">
          <span className="text-sm">{state}</span>
        </div>
        <Row label="Neuer Wert" hint="1 bis 7">
          <input
            type="number"
            min={1}
            max={7}
            value={id}
            onChange={(e) => setId(Number(e.target.value))}
            className="input w-20 text-center"
          />
          <button type="button" className="btn" onClick={() => busClient.send({ type: "deviceId", id })}>
            Setzen
          </button>
        </Row>
      </div>
      <p className="hint">
        Das Interface speichert diese Zahl dauerhaft; wofür sie dient, ist noch unklar, für den
        Betrieb spielt sie keine Rolle.
      </p>
    </section>
  );
}

export default function Setup() {
  const { status } = useAppState();
  const [cfg, setCfg] = useState<Connection | null>(null);
  const [ports, setPorts] = useState<PortInfo[]>([]);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState<{ ok: boolean; text: string } | null>(null);

  const loadPorts = () => {
    api.ports().then(setPorts).catch(() => setPorts([]));
  };

  useEffect(() => {
    api.connection().then(setCfg).catch(() => undefined);
    loadPorts();
  }, []);

  if (!cfg) return <p className="hint">Einstellungen werden geladen …</p>;

  const patch = (p: Partial<Connection>) => setCfg({ ...cfg, ...p });

  const save = async () => {
    setBusy(true);
    setMessage(null);
    try {
      const saved = await api.saveConnection(cfg);
      setCfg(saved);
      setMessage({ ok: true, text: "Gespeichert, Verbindung wird neu aufgebaut." });
    } catch (e) {
      setMessage({ ok: false, text: (e as Error).message });
    } finally {
      setBusy(false);
    }
  };

  const selectPort = (name: string) => {
    const p = ports.find((x) => x.name === name);
    // Remembering the USB identity matters: the device path changes between
    // reboots and USB sockets, especially on macOS.
    patch({ port: { name, vid: p?.vid, pid: p?.pid, serialNumber: p?.serialNumber } });
  };

  return (
    <div className="space-y-6">
      <p className="hint">Serieller Port und Protokoll dieser Anlage.</p>

      <section>
        <h2 className="section-title">Verbindung</h2>
        <div className="card">
          <Row label="Zentrale">
            <select className="input" value={cfg.driver} onChange={(e) => patch({ driver: e.target.value })}>
              <option value="lgb-mzs2">LGB MZS II über PC-Interface 55060</option>
            </select>
          </Row>
          <Row label="Betriebsart">
            <div className="segment w-full max-w-xs">
              <button type="button" aria-pressed={!cfg.simulated} onClick={() => patch({ simulated: false })}>
                Interface
              </button>
              <button type="button" aria-pressed={cfg.simulated} onClick={() => patch({ simulated: true })}>
                Simulator
              </button>
            </div>
          </Row>

          {!cfg.simulated && (
            <>
              <Row
                label="Serieller Port"
                hint={
                  cfg.port.serialNumber
                    ? `gemerkt über ${cfg.port.serialNumber}`
                    : "unter macOS /dev/cu.usbserial-…"
                }
              >
                <select className="input" value={cfg.port.name} onChange={(e) => selectPort(e.target.value)}>
                  <option value="">— bitte wählen —</option>
                  {ports.map((p) => (
                    <option key={p.name} value={p.name}>
                      {p.label}
                    </option>
                  ))}
                  {cfg.port.name && !ports.some((p) => p.name === cfg.port.name) && (
                    <option value={cfg.port.name}>{cfg.port.name} (nicht gefunden)</option>
                  )}
                </select>
                <button type="button" className="btn shrink-0" onClick={loadPorts}>
                  Suchen
                </button>
              </Row>
              <Row label="Baudrate" hint="fest 9600, 8N1">
                <input
                  className="input w-28 text-center"
                  type="number"
                  value={cfg.baud}
                  onChange={(e) => patch({ baud: Number(e.target.value) })}
                />
              </Row>
            </>
          )}

          {cfg.simulated && (
            <Row label="Virtuelle Handys" hint="Lok-Adressen, durch Komma getrennt">
              <input
                className="input"
                value={(cfg.simHandyLocos ?? []).join(", ")}
                onChange={(e) =>
                  patch({
                    simHandyLocos: e.target.value
                      .split(",")
                      .map((s) => Number(s.trim()))
                      .filter((n) => Number.isFinite(n) && n >= 0),
                  })
                }
              />
            </Row>
          )}
        </div>
      </section>

      <section>
        <h2 className="section-title">Protokoll</h2>
        <div className="card">
          <Row label="Mindestabstand" hint="Pause nach jedem Telegramm">
            <input
              className="input w-24 text-center"
              type="number"
              min={5}
              max={500}
              value={cfg.minGapMs}
              onChange={(e) => patch({ minGapMs: Number(e.target.value) })}
            />
            <span className="self-center text-sm text-black/50">ms</span>
          </Row>
          <Row label="Pause in Fahrstraßen" hint="zwischen zwei Stellbefehlen">
            <input
              className="input w-24 text-center"
              type="number"
              min={50}
              max={3000}
              value={cfg.routeGapMs}
              onChange={(e) => patch({ routeGapMs: Number(e.target.value) })}
            />
            <span className="self-center text-sm text-black/50">ms</span>
          </Row>
          <Row label="Halt-Wiederholungen" hint="wie oft ein Halt gesendet wird">
            <input
              className="input w-24 text-center"
              type="number"
              min={1}
              max={5}
              value={cfg.stopRepeats}
              onChange={(e) => patch({ stopRepeats: Number(e.target.value) })}
            />
          </Row>
          <Row label="Funktionen" hint="Adressbit 7 bei Funktionsbefehlen">
            <div className="segment w-full max-w-xs">
              <button
                type="button"
                aria-pressed={cfg.functionsTransparent}
                onClick={() => patch({ functionsTransparent: true })}
              >
                transparent
              </button>
              <button
                type="button"
                aria-pressed={!cfg.functionsTransparent}
                onClick={() => patch({ functionsTransparent: false })}
              >
                exklusiv
              </button>
            </div>
          </Row>
          <Row label="Loks sperren" hint="gegen die Universalhandys">
            <div className="segment w-full max-w-xs">
              <button
                type="button"
                aria-pressed={cfg.exclusiveByDefault}
                onClick={() => patch({ exclusiveByDefault: true })}
              >
                exklusiv
              </button>
              <button
                type="button"
                aria-pressed={!cfg.exclusiveByDefault}
                onClick={() => patch({ exclusiveByDefault: false })}
              >
                Co-Pilot
              </button>
            </div>
          </Row>
        </div>
        <p className="hint">
          {cfg.exclusiveByDefault
            ? "Exklusiv: Während ein Fahrpult fährt, erlischt die rote LED am Universalhandy und die Lok ist dort gesperrt. Die Zentrale sperrt aber nur eine Lok je Gerät: Eine zweite Lok — in einer Doppeltraktion oder an einem anderen Fahrpult — bleibt stehen. Für mehr als eine Lok Co-Pilot wählen."
            : "Co-Pilot: Die App fährt transparent mit, jedes Handy kann die Lok jederzeit übernehmen. Das Fahrpult zeigt das an und ist bis zur Freigabe durch das Handy gesperrt. Zwischen den Fahrpulten der App gilt die Sperre weiter."}
        </p>
      </section>

      <div className="flex flex-wrap items-center gap-3">
        <button type="button" className="btn btn-primary" onClick={save} disabled={busy}>
          {busy ? "Speichert …" : "Speichern & verbinden"}
        </button>
        {message && (
          <span className={`text-sm ${message.ok ? "text-green-700" : "text-lgb-red"}`}>{message.text}</span>
        )}
      </div>

      <section>
        <h2 className="section-title">Status</h2>
        <div className="card">
          <div className="card-row">
            <span className="text-sm text-black/55">Zustand</span>
            <span className="ml-auto text-sm">{status?.connected ? "verbunden" : "getrennt"}</span>
          </div>
          <Authenticity />
          <div className="card-row">
            <span className="text-sm text-black/55">Port</span>
            <span className="ml-auto truncate text-sm">{status?.port ?? "—"}</span>
          </div>
          <div className="card-row">
            <span className="text-sm text-black/55">Verworfene Bytes</span>
            <span className="ml-auto text-sm">{status?.droppedBytes ?? 0}</span>
          </div>
          {status?.error && (
            <div className="card-row">
              <span className="text-sm text-black/55">Fehler</span>
              <span className="ml-auto text-sm text-lgb-red">{status.error}</span>
            </div>
          )}
        </div>
      </section>

      <DeviceID />
    </div>
  );
}
