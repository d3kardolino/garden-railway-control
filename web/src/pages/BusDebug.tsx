import { useEffect, useMemo, useRef, useState } from "react";
import TrackPower from "../components/TrackPower";
import { busClient, useAppState } from "../lib/bus";
import type { LogEntry } from "../lib/types";

function time(iso: string) {
  const d = new Date(iso);
  return (
    d.toLocaleTimeString("de-DE", { hour12: false }) +
    "." +
    String(d.getMilliseconds()).padStart(3, "0")
  );
}

function LogTable({ entries }: { entries: LogEntry[] }) {
  const end = useRef<HTMLDivElement>(null);
  useEffect(() => {
    end.current?.scrollIntoView({ block: "end" });
  }, [entries.length]);

  return (
    <div className="h-[22rem] overflow-auto input font-mono text-xs">
      <table className="w-full">
        <tbody>
          {entries.map((e) => (
            <tr key={e.seq} className="border-b border-black/5 last:border-0">
              <td className="whitespace-nowrap px-2 py-0.5 text-black/50">{time(e.time)}</td>
              <td className="px-2 py-0.5">
                <span
                  className={`rounded px-1 font-bold ${
                    e.dir === "tx" ? "bg-lgb-red text-white" : "bg-black/70 text-white"
                  }`}
                >
                  {e.dir.toUpperCase()}
                </span>
              </td>
              <td className="whitespace-nowrap px-2 py-0.5 font-bold">{e.hex}</td>
              <td className="px-2 py-0.5">{e.text}</td>
              <td className="px-2 py-0.5 text-right text-black/50">{e.fromHandheld ? "Handy" : ""}</td>
            </tr>
          ))}
        </tbody>
      </table>
      <div ref={end} />
    </div>
  );
}

/** A deliberately plain control panel: this is the page used to bring the
 *  real interface up, so every button maps to exactly one telegram. */
function TestDrive() {
  const { caps, locos } = useAppState();
  const [addr, setAddr] = useState(3);
  const [step, setStep] = useState(0);
  const [forward, setForward] = useState(true);
  const [turnout, setTurnout] = useState(1);
  const loco = locos[addr];
  const maxStep = caps?.speedSteps ?? 14;
  const fnCount = caps?.functionCount ?? 8;

  const drive = (s: number, f = forward) => {
    setStep(s);
    setForward(f);
    busClient.send({ type: "speed", addr, step: s, forward: f });
  };

  return (
    <section className="card space-y-3 p-4">
      <h2 className="font-bold">Testfahrt</h2>
      <div className="flex flex-wrap items-end gap-3">
        <label className="text-sm">
          <span className="font-semibold">Lok</span>
          <input
            type="number"
            min={caps?.minLocoAddr ?? 0}
            max={caps?.maxLocoAddr ?? 22}
            value={addr}
            onChange={(e) => setAddr(Number(e.target.value))}
            className="ml-2 w-20 input"
          />
        </label>
        <div className="display px-3 py-1 text-lg font-bold">
          {loco?.emergency ? "NOT" : (loco?.step ?? 0)} / {maxStep} {(loco?.forward ?? forward) ? "▶" : "◀"}
        </div>
        <span className="text-sm text-black/60">
          {loco?.owner.kind === "handheld"
            ? "Handy fährt diese Lok"
            : loco?.owner.kind === "controller"
              ? loco.owner.controller
                ? `Steuerung ${loco.owner.controller}`
                : "Testpult (diese Seite)"
              : "frei"}
        </span>
      </div>

      <div className="flex flex-wrap items-center gap-2">
        <button type="button" className={`btn px-3 py-2 ${!forward ? "btn-primary" : ""}`} onClick={() => drive(step, false)}>
          ◀
        </button>
        <input
          type="range"
          min={0}
          max={maxStep}
          value={step}
          onChange={(e) => drive(Number(e.target.value))}
          className="h-8 min-w-48 flex-1 accent-[var(--color-lgb-red)]"
        />
        <button type="button" className={`btn px-3 py-2 ${forward ? "btn-primary" : ""}`} onClick={() => drive(step, true)}>
          ▶
        </button>
        <button type="button" className="btn px-4 py-2" onClick={() => drive(0)}>
          ◯ Halt
        </button>
        <button
          type="button"
          className="btn btn-primary px-4 py-2"
          onClick={() => busClient.send({ type: "estop", addr })}
        >
          NOTHALT
        </button>
        <button type="button" className="btn px-3 py-2 text-sm" onClick={() => busClient.send({ type: "estopAll" })}>
          Alle anhalten
        </button>
      </div>

      <div className="flex flex-wrap gap-2">
        <button
          type="button"
          className={`btn h-10 w-12 ${loco?.light ? "btn-primary" : ""}`}
          onClick={() => busClient.send({ type: "fn", addr, fn: 0 })}
          title="Licht (FL)"
        >
          ☀
        </button>
        {Array.from({ length: fnCount }, (_, i) => i + 1).map((n) => (
          <button
            key={n}
            type="button"
            className={`btn h-10 w-12 ${loco?.functions?.[n - 1] ? "btn-primary" : ""}`}
            onClick={() => busClient.send({ type: "fn", addr, fn: n })}
          >
            F{n}
          </button>
        ))}
        <button
          type="button"
          className="btn px-3 text-sm"
          onClick={() => busClient.send({ type: "resetFn", addr })}
          title="Funktionen sind Impulse ohne Rückmeldung – hier lässt sich die Annahme zurücksetzen."
        >
          Annahme zurücksetzen
        </button>
      </div>

      <div className="flex flex-wrap items-end gap-2">
        <label className="text-sm">
          <span className="font-semibold">Weiche</span>
          <input
            type="number"
            min={caps?.minTurnoutAddr ?? 1}
            max={caps?.maxTurnoutAddr ?? 128}
            value={turnout}
            onChange={(e) => setTurnout(Number(e.target.value))}
            className="ml-2 w-20 input"
          />
        </label>
        <button
          type="button"
          className="btn px-4 py-2"
          onClick={() => busClient.send({ type: "turnout", addr: turnout, branch: false })}
        >
          Gerade
        </button>
        <button
          type="button"
          className="btn px-4 py-2"
          onClick={() => busClient.send({ type: "turnout", addr: turnout, branch: true })}
        >
          Abzweig
        </button>
        <button
          type="button"
          className="btn px-4 py-2 text-sm"
          onClick={() => busClient.send({ type: "release", addr })}
        >
          Lok {addr} freigeben
        </button>
      </div>
    </section>
  );
}

function RawSend() {
  const [hex, setHex] = useState("07 00 81 86");
  return (
    <section className="card space-y-2 p-4">
      <h2 className="font-bold">Rohtelegramm senden</h2>
      <p className="text-xs text-black/55">
        Drei Bytes genügen, die XOR-Prüfsumme wird ergänzt. Vier Bytes werden gegen die Prüfsumme
        geprüft.
      </p>
      <div className="flex gap-2">
        <input
          value={hex}
          onChange={(e) => setHex(e.target.value)}
          className="w-full input"
        />
        <button type="button" className="btn px-4 py-2" onClick={() => busClient.send({ type: "raw", hex })}>
          Senden
        </button>
      </div>
    </section>
  );
}

export default function BusDebug() {
  const { log, status, lastError } = useAppState();
  const [filter, setFilter] = useState("");
  const [paused, setPaused] = useState(false);
  const frozen = useRef<LogEntry[]>([]);

  if (!paused) frozen.current = log;
  const source = paused ? frozen.current : log;

  const entries = useMemo(() => {
    const q = filter.trim().toLowerCase();
    if (!q) return source;
    return source.filter(
      (e) => e.hex.toLowerCase().includes(q) || e.text.toLowerCase().includes(q) || e.dir === q,
    );
  }, [source, filter]);

  const exportCsv = () => {
    const rows = ["zeit;richtung;telegramm;bedeutung"].concat(
      source.map((e) => `${e.time};${e.dir};${e.hex};${e.text}`),
    );
    const url = URL.createObjectURL(new Blob([rows.join("\n")], { type: "text/csv" }));
    const a = document.createElement("a");
    a.href = url;
    a.download = `mzs-bus-${new Date().toISOString().slice(0, 19)}.csv`;
    a.click();
    URL.revokeObjectURL(url);
  };

  return (
    <div className="space-y-4">
      <p className="hint">
        {status?.connected ? status.port : "getrennt"} · {source.length} Telegramme ·{" "}
        {status?.droppedBytes ?? 0} verworfene Bytes
      </p>

      {lastError && (
        <div className="rounded-lg border border-lgb-red bg-white px-3 py-2 text-sm text-lgb-red">
          {lastError.message}
          <button type="button" className="ml-3 underline" onClick={() => busClient.clearError()}>
            ausblenden
          </button>
        </div>
      )}

      <section className="card p-4">
        <TrackPower />
      </section>

      <section className="card space-y-3 p-4">
        <div className="flex flex-wrap gap-2">
          <input
            placeholder="Filter: Hex, Text oder tx/rx"
            value={filter}
            onChange={(e) => setFilter(e.target.value)}
            className="min-w-48 flex-1 input"
          />
          <button type="button" className={`btn px-4 py-2 text-sm ${paused ? "btn-primary" : ""}`} onClick={() => setPaused(!paused)}>
            {paused ? "Weiter" : "Pause"}
          </button>
          <button type="button" className="btn px-4 py-2 text-sm" onClick={exportCsv}>
            Export CSV
          </button>
          <button type="button" className="btn px-4 py-2 text-sm" onClick={() => busClient.send({ type: "clearLog" })}>
            Leeren
          </button>
        </div>
        <LogTable entries={entries} />
      </section>

      <TestDrive />
      <RawSend />
    </div>
  );
}
