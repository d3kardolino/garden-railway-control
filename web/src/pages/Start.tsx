import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import QrCode from "../components/QrCode";
import { useAppState } from "../lib/bus";
import { controllerName, locoName, useRoster } from "../lib/roster";

/** The start screen of the page plan: pick one of the five controllers, or
 *  head into the setup area. */
export default function Start() {
  const { caps, selections, locos, power, status, online } = useAppState();
  const { roster } = useRoster();

  // Unter welchen Adressen dieser Rechner im Heimnetz erreichbar ist. Das
  // Telefon steht am anderen Ende der Anlage, und niemand tippt gern eine
  // IP-Adresse ab — ein Tipp auf die Zeile zeigt sie als QR-Code.
  const [urls, setUrls] = useState<string[]>([]);
  const [showQr, setShowQr] = useState(false);
  useEffect(() => {
    fetch("/api/addresses")
      .then((r) => r.json())
      .then((d) => setUrls(d.urls ?? []))
      .catch(() => setUrls([]));
  }, []);

  const [version, setVersion] = useState("");
  useEffect(() => {
    fetch("/api/version")
      .then((r) => r.json())
      .then((d) => setVersion(d.version ?? ""))
      .catch(() => setVersion(""));
  }, []);

  const atHandheld = Object.values(locos).filter((l) => l.owner.kind === "handheld").length;
  const addresses = (caps?.maxLocoAddr ?? 22) - (caps?.minLocoAddr ?? 0) + 1;

  return (
    <div className="space-y-6">
      <section>
        <h1 className="section-title">Steuerung wählen</h1>
        <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-5">
          {[1, 2, 3, 4, 5].map((n) => {
            const members = selections[n] ?? [];
            const busy = members.length > 0;
            return (
              <Link
                key={n}
                to={`/c/${n}`}
                className="card flex aspect-square flex-col items-center justify-center gap-1 p-3 text-center transition-transform active:scale-[0.97]"
              >
                <span className="text-4xl font-black leading-none">{n}</span>
                <span className="line-clamp-2 text-[0.7rem] font-semibold uppercase tracking-wide text-black/45">
                  {controllerName(roster, n)}
                </span>
                <span
                  className={`mt-1 line-clamp-2 text-xs ${busy ? "font-semibold text-lgb-red" : "text-black/45"}`}
                >
                  {busy ? members.map((m) => locoName(roster, m.addr)).join(" + ") : "frei"}
                </span>
              </Link>
            );
          })}
        </div>
      </section>

      <section>
        <h2 className="section-title">Anlage</h2>
        <div className="card">
          {urls.length > 0 && (
            <button
              type="button"
              onClick={() => setShowQr(true)}
              className="card-row w-full text-left active:bg-black/5"
            >
              <span className="text-sm text-black/55">Adresse</span>
              <span className="ml-auto flex items-center gap-2 text-right text-sm font-semibold">
                {urls[0].replace("http://", "")}
                <span aria-hidden="true" className="text-black/35">
                  ⧉
                </span>
              </span>
            </button>
          )}
          <div className="card-row">
            <span className="text-sm text-black/55">Verbindung</span>
            <span className="ml-auto flex items-center gap-2 text-right text-sm">
              <span
                className={`inline-block h-2.5 w-2.5 rounded-full ${
                  online && status?.connected ? "bg-green-500" : "bg-lgb-red"
                }`}
              />
              {!online
                ? "Server nicht erreichbar"
                : status?.connected
                  ? (status.simulated ? "Simulator" : status.port)
                  : (status?.error ?? "getrennt")}
            </span>
          </div>
          <div className="card-row">
            <span className="text-sm text-black/55">Fahrstrom</span>
            <span className="ml-auto flex items-center gap-2 text-right text-sm">
              <span
                className={`inline-block h-2.5 w-2.5 rounded-full ${
                  !power?.known ? "bg-black/25" : power.on ? "bg-green-500" : "bg-lgb-red"
                }`}
              />
              {!power?.known
                ? "meldet sich erst beim nächsten Wechsel"
                : power.on
                  ? "Fahrbetrieb"
                  : power.tripped
                    ? "STOP – vermutlich Überlast"
                    : "STOP"}
            </span>
          </div>
          <div className="card-row">
            <span className="text-sm text-black/55">Zentrale</span>
            <span className="ml-auto text-right text-sm font-semibold">{caps?.name ?? "—"}</span>
          </div>
          {caps && (
            <div className="card-row">
              <span className="text-sm text-black/55">Umfang</span>
              <span className="ml-auto text-right text-sm">
                {caps.speedSteps} Fahrstufen · Lok {caps.minLocoAddr}–{caps.maxLocoAddr} · Weichen{" "}
                {caps.minTurnoutAddr}–{caps.maxTurnoutAddr}
              </span>
            </div>
          )}
          <div className="card-row">
            <span className="text-sm text-black/55">Loks benannt</span>
            <span className="ml-auto text-sm">
              {roster.locos.length} von {addresses}
              {roster.consists.length > 0 && ` · ${roster.consists.length} Doppeltraktionen`}
            </span>
          </div>
          <div className="card-row">
            <span className="text-sm text-black/55">Gerade am Handy</span>
            <span className="ml-auto text-sm">
              {atHandheld === 0 ? "keine Lok" : `${atHandheld} Lok${atHandheld > 1 ? "s" : ""}`}
            </span>
          </div>
          {version && (
            <div className="card-row">
              <span className="text-sm text-black/55">Version</span>
              <span className="ml-auto text-right text-sm">{version}</span>
            </div>
          )}
        </div>
      </section>

      <section>
        <h2 className="section-title">Einrichtung</h2>
        <div className="card">
          {[
            ["/einrichtung/loks", "Loks", "Namen und Bilder der 22 Adressen"],
            ["/einrichtung/traktionen", "Doppeltraktionen", "Kombinationen der Zentrale eintragen"],
            ["/einrichtung/gleisplan", "Gleisplan", "Spurplan zeichnen, Adressen und Bereiche"],
            ["/einrichtung/steuerungen", "Steuerungen", "Den fünf Fahrpulten Namen geben"],
            ["/einrichtung", "Interface", "Serieller Port, Protokoll, Echtheitsprüfung"],
            ["/einrichtung/sicherung", "Sicherung", "Einrichtung aus- und wieder einlesen"],
            ["/einrichtung/logo", "App-Logo", "Eigenes Bild als Symbol der App"],
            ["/bus", "Bus-Debug", "Mitschnitt und Testfahrt"],
            ["/lizenzen", "Lizenzen", "Diese App und die eingebauten Bibliotheken"],
          ].map(([to, title, hint]) => (
            <Link key={to} to={to} className="card-row active:bg-black/5">
              <span className="min-w-0">
                <span className="block text-sm font-semibold">{title}</span>
                <span className="block text-xs text-black/50">{hint}</span>
              </span>
              <span className="ml-auto text-black/30">›</span>
            </Link>
          ))}
        </div>
      </section>

      {showQr && (
        <div
          className="fixed inset-0 z-30 flex items-center justify-center bg-black/50 p-4"
          onClick={() => setShowQr(false)}
        >
          <div className="card w-full max-w-sm space-y-3 p-4 text-center" onClick={(e) => e.stopPropagation()}>
            <h2 className="font-bold">Mit dem Telefon öffnen</h2>
            <p className="hint px-0">
              Mit der Kamera scannen. Das Telefon muss im selben Netz sein.
            </p>
            <span className="mx-auto block w-max rounded-xl border border-black/10 p-2">
              <QrCode text={urls[0]} size={232} />
            </span>
            <p className="font-mono text-sm">{urls[0]}</p>
            {urls.length > 1 && (
              <p className="hint px-0">
                Weitere Netzwerke dieses Rechners: {urls.slice(1).join(", ")}
              </p>
            )}
            <button type="button" className="btn w-full" onClick={() => setShowQr(false)}>
              Schließen
            </button>
          </div>
        </div>
      )}
    </div>
  );
}
