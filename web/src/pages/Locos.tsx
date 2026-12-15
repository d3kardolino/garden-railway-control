import { useMemo, useState } from "react";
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
              Keine Bilder. Die LGB-Katalogbilder lassen sich weiter unten auf dieser Seite
              importieren.
            </p>
          )}
        </div>
      </div>
    </div>
  );
}

function LibraryImport({ count, onDone }: { count: number; onDone: () => void }) {
  const [dir, setDir] = useState("");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);

  const run = async (path: string) => {
    setBusy(true);
    setMessage("");
    try {
      const res = await fetch("/api/library/import", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ dir: path }),
      });
      const body = (await res.json()) as { imported?: number; error?: string };
      if (!res.ok) throw new Error(body.error ?? "Fehler");
      setMessage(`${body.imported} Bilder importiert.`);
      onDone();
    } catch (e) {
      setMessage((e as Error).message);
    } finally {
      setBusy(false);
    }
  };

  const clear = async () => {
    setBusy(true);
    await fetch("/api/library", { method: "DELETE" });
    setMessage("Katalogbilder entfernt.");
    onDone();
    setBusy(false);
  };

  return (
    <section className="card space-y-3 p-4">
      <h2 className="font-bold">Bildbibliothek</h2>
      <p className="text-sm text-black/60">
        {count > 0
          ? `${count} Katalogbilder sind importiert.`
          : "Noch keine Katalogbilder importiert."}{" "}
        Gemeint sind die Lok-Silhouetten der LGB Central Station: 48 Pixel hoch, eine Datei je
        Artikelnummer. Eigene Fotos lassen sich beim Bearbeiten einer Lok direkt hochladen.
      </p>
      <div className="flex flex-wrap gap-2">
        <input
          value={dir}
          onChange={(e) => setDir(e.target.value)}
          placeholder="Ordner auf diesem Rechner, z. B. /Users/…/Lokbilder"
          className="min-w-64 flex-1 input"
        />
        <button
          type="button"
          disabled={busy || !dir.trim()}
          className="btn px-4 py-2 text-sm disabled:opacity-40"
          onClick={() => void run(dir.trim())}
        >
          Importieren
        </button>
        {count > 0 && (
          <button type="button" disabled={busy} className="btn px-4 py-2 text-sm" onClick={clear}>
            Katalogbilder löschen
          </button>
        )}
      </div>
      {message && <p className="text-sm">{message}</p>}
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
