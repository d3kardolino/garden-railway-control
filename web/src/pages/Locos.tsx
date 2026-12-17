import { useMemo, useRef, useState } from "react";
import LocoImage from "../components/LocoImage";
import { useAppState } from "../lib/bus";
import { useRoster } from "../lib/roster";
import type { RosterImage } from "../lib/types";

function ImageChooser({
  images,
  current,
  onPick,
  onClose,
  onUploaded,
}: {
  images: RosterImage[];
  current?: string;
  onPick: (id: string) => void;
  onClose: () => void;
  onUploaded: () => void;
}) {
  const [query, setQuery] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  const shown = useMemo(() => {
    const q = query.trim().toLowerCase();
    return q ? images.filter((i) => i.label.toLowerCase().includes(q)) : images;
  }, [images, query]);

  const upload = async (file: File) => {
    setBusy(true);
    setError("");
    try {
      const body = new FormData();
      body.append("file", file);
      const res = await fetch("/api/images", { method: "POST", body });
      if (!res.ok) throw new Error(((await res.json()) as { error?: string }).error ?? "Fehler");
      const img = (await res.json()) as RosterImage;
      onUploaded();
      onPick(img.id);
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="fixed inset-0 z-20 flex items-center justify-center bg-black/40 p-4">
      <div className="card flex max-h-[85vh] w-full max-w-3xl flex-col gap-3 p-4">
        <div className="flex items-center gap-2">
          <h2 className="font-bold">Bild wählen</h2>
          <input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Suchen, z. B. Artikelnummer"
            className="ml-auto w-56 input"
          />
          <button type="button" className="btn px-3 py-1.5 text-sm" onClick={onClose}>
            Schließen
          </button>
        </div>

        <div className="flex flex-wrap items-center gap-2 text-sm">
          <label className="btn cursor-pointer px-3 py-1.5">
            Eigenes Bild hochladen
            <input
              type="file"
              accept="image/png,image/jpeg,image/gif"
              className="hidden"
              onChange={(e) => {
                const f = e.target.files?.[0];
                if (f) void upload(f);
              }}
            />
          </label>
          {current && (
            <button type="button" className="btn px-3 py-1.5" onClick={() => onPick("")}>
              Bild entfernen
            </button>
          )}
          {busy && <span className="text-black/60">lädt …</span>}
          {error && <span className="text-lgb-red">{error}</span>}
        </div>

        <div className="grid flex-1 grid-cols-2 gap-2 overflow-auto sm:grid-cols-4">
          {shown.map((img) => (
            <button
              key={img.id}
              type="button"
              onClick={() => onPick(img.id)}
              className={`btn flex flex-col items-center gap-1 p-2 ${img.id === current ? "btn-primary" : ""}`}
            >
              <LocoImage image={img} className="h-12 w-full" />
              <span className="w-full truncate text-xs font-normal">{img.label}</span>
            </button>
          ))}
          {shown.length === 0 && (
            <p className="col-span-full text-sm text-black/60">
              Keine Bilder. Weiter unten auf dieser Seite kannst du die LGB-Lokbilder hochladen.
            </p>
          )}
        </div>
      </div>
    </div>
  );
}

/** The LGB pictures as a set: the zip from LGB's website, or the pictures out
 *  of it. Safari unpacks a zip by itself and leaves only the folder, so both
 *  have to work. */
function LibraryImport({ count, onDone }: { count: number; onDone: () => void }) {
  const [message, setMessage] = useState<{ ok: boolean; text: string } | null>(null);
  const [busy, setBusy] = useState(false);
  const input = useRef<HTMLInputElement>(null);

  const upload = async (files: FileList) => {
    setBusy(true);
    setMessage(null);
    try {
      const form = new FormData();
      for (const f of files) form.append("file", f);
      const res = await fetch("/api/library/import", { method: "POST", body: form });
      const body = (await res.json()) as { imported?: number; known?: number; error?: string };
      if (!res.ok) throw new Error(body.error ?? "Fehler");
      const { imported = 0, known = 0 } = body;
      const added = imported === 1 ? "1 Bild hochgeladen." : `${imported} Bilder hochgeladen.`;
      const skipped = known === 1 ? "1 Bild war schon da." : `${known} Bilder waren schon da.`;
      setMessage({
        ok: true,
        text: [imported > 0 && added, known > 0 && skipped].filter(Boolean).join(" "),
      });
      onDone();
    } catch (e) {
      setMessage({ ok: false, text: `Das hat nicht geklappt: ${(e as Error).message}.` });
    } finally {
      setBusy(false);
      if (input.current) input.current.value = "";
    }
  };

  const clear = async () => {
    setBusy(true);
    await fetch("/api/library", { method: "DELETE" });
    setMessage({ ok: true, text: "LGB-Lokbilder gelöscht." });
    onDone();
    setBusy(false);
  };

  return (
    <section className="card space-y-3 p-4">
      <h2 className="font-bold">Bildbibliothek</h2>
      <p className="text-sm text-black/60">
        Hier kannst du die LGB-Lokbilder der Märklin Central Station hochladen. LGB bietet sie{" "}
        <a
          href="https://www.lgb.de/service/technische-informationen/lokbilder"
          target="_blank"
          rel="noreferrer"
          className="font-semibold text-lgb-red underline"
        >
          zum Herunterladen
        </a>{" "}
        an. Wähle danach hier die ZIP-Datei aus. Ist sie schon entpackt, wähle alle Bilder im Ordner
        aus.
      </p>
      <p className="text-sm text-black/60">
        Eigene Fotos lädst du oben direkt bei der Lok hoch. Klicke dafür auf ihr Bild.
      </p>
      {count > 0 && <p className="text-sm">LGB-Lokbilder in der Bibliothek: {count}</p>}
      <div className="flex flex-wrap gap-2">
        <input
          ref={input}
          type="file"
          multiple
          accept=".zip,application/zip,image/png,image/jpeg,image/gif"
          className="hidden"
          onChange={(e) => {
            if (e.target.files?.length) void upload(e.target.files);
          }}
        />
        <button
          type="button"
          disabled={busy}
          className="btn btn-primary"
          onClick={() => input.current?.click()}
        >
          {busy ? "Lädt …" : "ZIP oder Bilder auswählen"}
        </button>
        {count > 0 && (
          <button type="button" disabled={busy} className="btn" onClick={() => void clear()}>
            LGB-Lokbilder löschen
          </button>
        )}
      </div>
      {message && (
        <p className={`text-sm ${message.ok ? "text-green-700" : "text-lgb-red"}`}>{message.text}</p>
      )}
    </section>
  );
}

/** The roster: one row per loco address the command station supports. */
export default function Locos() {
  const { caps } = useAppState();
  const { roster, reload } = useRoster();
  const [choosing, setChoosing] = useState<number | null>(null);
  const [drafts, setDrafts] = useState<Record<number, string>>({});

  const min = caps?.minLocoAddr ?? 0;
  const max = caps?.maxLocoAddr ?? 22;
  const addresses = Array.from({ length: max - min + 1 }, (_, i) => min + i);
  const libraryCount = roster.images.filter((i) => i.source === "library").length;

  const save = async (addr: number, name: string, imageId: string | undefined) => {
    await fetch(`/api/locos/${addr}`, {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ name, imageId: imageId ?? "" }),
    });
    reload();
  };

  const entry = (addr: number) => roster.locos.find((l) => l.addr === addr);
  const nameOf = (addr: number) => drafts[addr] ?? entry(addr)?.name ?? "";

  return (
    <div className="space-y-4">
      <p className="hint">
        Adressen {min} bis {max}. Ein leerer Name entfernt die Lok wieder aus der Liste.
      </p>

      <section className="card divide-y divide-black/10">
        {addresses.map((addr) => {
          const e = entry(addr);
          const image = roster.images.find((i) => i.id === e?.imageId);
          return (
            <div key={addr} className="flex flex-wrap items-center gap-3 p-3">
              <span className="w-10 text-right font-mono text-sm font-bold">{addr}</span>
              <button
                type="button"
                className="shrink-0"
                onClick={() => setChoosing(addr)}
                title="Bild wählen"
              >
                <LocoImage image={image} className="h-11 w-24" />
              </button>
              <input
                value={nameOf(addr)}
                placeholder="— nicht belegt —"
                onChange={(ev) => setDrafts({ ...drafts, [addr]: ev.target.value })}
                onBlur={() => {
                  if (drafts[addr] === undefined) return;
                  void save(addr, drafts[addr].trim(), e?.imageId);
                  setDrafts((d) => {
                    const { [addr]: _drop, ...rest } = d;
                    return rest;
                  });
                }}
                className="min-w-40 flex-1 input"
              />
            </div>
          );
        })}
      </section>

      <LibraryImport count={libraryCount} onDone={reload} />

      {choosing !== null && (
        <ImageChooser
          images={roster.images}
          current={entry(choosing)?.imageId}
          onPick={(id) => {
            const name = nameOf(choosing) || `Lok ${choosing}`;
            void save(choosing, name, id);
            setChoosing(null);
          }}
          onUploaded={reload}
          onClose={() => setChoosing(null)}
        />
      )}
    </div>
  );
}
