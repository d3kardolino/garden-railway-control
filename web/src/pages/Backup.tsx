import { useRef, useState } from "react";
import { useAsk } from "../components/Ask";

/** Die ganze Einrichtung sichern und wiederherstellen.
 *
 *  Die Sicherung ist ein ZIP: eine JSON-Datei mit allen Tabellen und
 *  daneben die Bilddateien. Beim Einlesen wird die bestehende Einrichtung
 *  ersetzt, nicht ergänzt — eine Mischung aus zwei Ständen wäre schwerer
 *  zu durchschauen als ein klarer Austausch. */
export default function Backup() {
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState<{ ok: boolean; text: string } | null>(null);
  const [withSettings, setWithSettings] = useState(false);
  const file = useRef<HTMLInputElement>(null);
  const { askConfirm, dialog } = useAsk();

  const restore = async (chosen: File) => {
    const ok = await askConfirm(
      "Einrichtung ersetzen?",
      `„${chosen.name}" wird eingelesen. Loks, Bilder, Doppeltraktionen, Steuerungen und ` +
        "alle Gleispläne werden dabei durch den Stand aus der Sicherung ersetzt.",
      "Einlesen",
    );
    if (!ok) return;

    setBusy(true);
    setMessage(null);
    try {
      const res = await fetch(`/api/import?settings=${withSettings ? 1 : 0}`, {
        method: "POST",
        body: chosen,
      });
      const body = await res.json();
      if (!res.ok) throw new Error(body.error ?? res.statusText);
      setMessage({
        ok: true,
        text: `Eingelesen: ${body.loks} Loks, ${body.gleisplaene} Gleispläne, ${body.bilder} Bilder.`,
      });
    } catch (e) {
      setMessage({ ok: false, text: (e as Error).message });
    } finally {
      setBusy(false);
      if (file.current) file.current.value = "";
    }
  };

  return (
    <div className="space-y-6">
      <p className="hint">
        Die Sicherung enthält alles, was du eingerichtet hast: Loks mit ihren Bildern,
        Doppeltraktionen, die Namen der Steuerungen, alle Gleispläne mit Bereichen und die
        Belegung der Stellwerkstasten. Was gerade auf der Anlage passiert, gehört nicht dazu.
      </p>

      <section>
        <h2 className="section-title">Sichern</h2>
        <div className="card">
          <div className="card-row">
            <span className="min-w-0">
              <span className="block text-sm font-semibold">Einrichtung herunterladen</span>
              <span className="block text-xs text-black/50">
                Eine ZIP-Datei mit allen Daten und Bildern
              </span>
            </span>
            <a className="btn btn-primary ml-auto" href="/api/export" download>
              Herunterladen
            </a>
          </div>
        </div>
      </section>

      <section>
        <h2 className="section-title">Wiederherstellen</h2>
        <div className="card">
          <div className="card-row">
            <span className="min-w-0">
              <span className="block text-sm font-semibold">Sicherung einlesen</span>
              <span className="block text-xs text-black/50">
                Ersetzt die bestehende Einrichtung vollständig
              </span>
            </span>
            <input
              ref={file}
              type="file"
              accept=".zip,application/zip"
              className="hidden"
              onChange={(e) => {
                const chosen = e.target.files?.[0];
                if (chosen) void restore(chosen);
              }}
            />
            <button
              type="button"
              className="btn ml-auto"
              disabled={busy}
              onClick={() => file.current?.click()}
            >
              {busy ? "Liest ein …" : "Datei wählen"}
            </button>
          </div>
          <div className="card-row">
            <span className="min-w-0">
              <span className="block text-sm font-semibold">Verbindungseinstellungen mit einlesen</span>
              <span className="block text-xs text-black/50">
                Serieller Port und Protokollwerte. Aus, weil der Port auf einem
                anderen Rechner anders heißt — und eine falsche Angabe die Verbindung kappt.
              </span>
            </span>
            <button
              type="button"
              className={`btn ml-auto ${withSettings ? "btn-primary" : ""}`}
              onClick={() => setWithSettings(!withSettings)}
            >
              {withSettings ? "Ja" : "Nein"}
            </button>
          </div>
        </div>
      </section>

      {message && (
        <p className={`text-sm ${message.ok ? "text-green-700" : "text-lgb-red"}`}>{message.text}</p>
      )}

      {dialog}
    </div>
  );
}
