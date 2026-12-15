import { useEffect, useRef, useState } from "react";
import { refreshFavicon } from "../lib/favicon";

/** The app symbol on the home screen and in the browser tab. Any picture can
 *  be uploaded; the server cuts a square out of the middle and derives every
 *  size from it. */
export default function AppLogo() {
  const [custom, setCustom] = useState<boolean | null>(null);
  const [version, setVersion] = useState(0);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState<{ ok: boolean; text: string } | null>(null);
  const input = useRef<HTMLInputElement>(null);

  useEffect(() => {
    fetch("/api/logo")
      .then((r) => r.json())
      .then((b: { custom: boolean }) => setCustom(b.custom))
      .catch(() => setCustom(false));
  }, []);

  const done = (isCustom: boolean, text: string) => {
    setCustom(isCustom);
    setVersion(Date.now());
    setMessage({ ok: true, text });
    refreshFavicon();
  };

  const upload = async (file: File) => {
    setBusy(true);
    setMessage(null);
    try {
      const form = new FormData();
      form.append("file", file);
      const res = await fetch("/api/logo", { method: "PUT", body: form });
      if (!res.ok) {
        const body = (await res.json().catch(() => null)) as { error?: string } | null;
        throw new Error(body?.error ?? `${res.status} ${res.statusText}`);
      }
      done(true, "Neues Logo gespeichert.");
    } catch (e) {
      setMessage({ ok: false, text: (e as Error).message });
    } finally {
      setBusy(false);
      if (input.current) input.current.value = "";
    }
  };

  const reset = async () => {
    setBusy(true);
    setMessage(null);
    try {
      await fetch("/api/logo", { method: "DELETE" });
      done(false, "Eingebautes Logo wird wieder verwendet.");
    } finally {
      setBusy(false);
    }
  };

  if (custom === null) return <p className="hint">Logo wird geladen …</p>;

  const src = custom ? `/api/logo/image?v=${version}` : `/icon-512.png?v=${version}`;

  return (
    <section className="space-y-3">
      <div className="card">
        <div className="card-row gap-4">
          <img src={src} alt="App-Logo" className="h-24 w-24 shrink-0 rounded-2xl border border-black/10 bg-white" />
          <span className="text-sm">
            {custom ? "Eigenes Logo" : "Eingebautes Logo"}
          </span>
        </div>
        <div className="card-row flex-wrap gap-2">
          <input
            ref={input}
            type="file"
            accept="image/png,image/jpeg,image/gif"
            className="hidden"
            onChange={(e) => {
              const f = e.target.files?.[0];
              if (f) void upload(f);
            }}
          />
          <button type="button" className="btn btn-primary" disabled={busy} onClick={() => input.current?.click()}>
            {busy ? "Lädt …" : "Bild hochladen"}
          </button>
          {custom && (
            <button type="button" className="btn" disabled={busy} onClick={() => void reset()}>
              Eingebautes Logo verwenden
            </button>
          )}
        </div>
      </div>
      {message && (
        <p className={`text-sm ${message.ok ? "text-green-700" : "text-lgb-red"}`}>{message.text}</p>
      )}
      <p className="hint">
        PNG, JPEG oder GIF. Aus der Mitte wird ein Quadrat ausgeschnitten. Auf dem Telefon erscheint
        das neue Logo erst, wenn die App neu zum Home-Bildschirm hinzugefügt wird.
      </p>
    </section>
  );
}
