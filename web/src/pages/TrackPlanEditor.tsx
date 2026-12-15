import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import TrackTile, { TileShape } from "../components/TrackTile";
import { useAsk } from "../components/Ask";
import { api } from "../lib/api";
import {
  DEFAULT_RESET_SECONDS,
  TILE_KINDS,
  TILE_LABELS,
  type Area,
  type Tile,
  type TileKind,
  type TrackPlan,
  needsAddress,
  needsSecondAddress,
  tileAt,
} from "../lib/track";

type Tool = TileKind | "rotate" | "erase" | "edit" | "area";

const CELL = 34;

const blankTile = (x: number, y: number, kind: TileKind, rotation: number): Tile => ({
  x,
  y,
  kind,
  rotation,
  address: 0,
  invert: false,
  address2: 0,
  invert2: false,
  label: "",
  autoReset: false,
  resetSeconds: DEFAULT_RESET_SECONDS,
});

/** Der Gleisplan-Editor: ein Raster, ein Baukasten und immer genau ein
 *  Werkzeug in der Hand. Gespeichert wird der Plan als Ganzes. */
export default function TrackPlanEditor() {
  const [plans, setPlans] = useState<TrackPlan[]>([]);
  const [plan, setPlan] = useState<TrackPlan | null>(null);
  const [tool, setTool] = useState<Tool>("straight");
  const [rotation, setRotation] = useState(0);
  const [dirty, setDirty] = useState(false);
  const [editing, setEditing] = useState<Tile | null>(null);
  const [message, setMessage] = useState("");
  const { askText, askConfirm, dialog } = useAsk();

  // Rahmen ziehen. redrawing hält fest, dass ein vorhandener Bereich neu
  // aufgezogen wird statt eines neuen.
  const gridRef = useRef<HTMLDivElement>(null);
  const [drag, setDrag] = useState<{ x0: number; y0: number; x1: number; y1: number } | null>(null);
  const [redrawing, setRedrawing] = useState<Area | null>(null);

  const loadPlans = useCallback(async () => {
    const list = await api.trackPlans();
    setPlans(list);
    return list;
  }, []);

  const open = useCallback(async (id: number) => {
    const p = await api.trackPlan(id);
    setPlan(p);
    setDirty(false);
  }, []);

  useEffect(() => {
    void loadPlans().then((list) => {
      if (list.length > 0) void open(list[0].id);
    });
  }, [loadPlans, open]);

  const patchPlan = (next: Partial<TrackPlan>) => {
    if (!plan) return;
    setPlan({ ...plan, ...next });
    setDirty(true);
  };

  const cellFromEvent = (e: React.PointerEvent) => {
    const box = gridRef.current?.getBoundingClientRect();
    if (!box || !plan) return null;
    const x = Math.floor((e.clientX - box.left) / CELL);
    const y = Math.floor((e.clientY - box.top) / CELL);
    if (x < 0 || y < 0 || x >= plan.cols || y >= plan.rows) return null;
    return { x, y };
  };

  const applyTool = (x: number, y: number) => {
    if (!plan) return;
    const existing = tileAt(plan.tiles, x, y);
    const without = plan.tiles.filter((t) => !(t.x === x && t.y === y));

    switch (tool) {
      case "erase":
        if (existing) patchPlan({ tiles: without });
        return;
      case "rotate":
        if (existing)
          patchPlan({ tiles: [...without, { ...existing, rotation: (existing.rotation + 1) & 7 }] });
        return;
      case "edit":
        if (existing) setEditing(existing);
        return;
      case "area":
        return;
      default:
        patchPlan({ tiles: [...without, blankTile(x, y, tool, rotation)] });
    }
  };

  const onPointerDown = (e: React.PointerEvent) => {
    const cell = cellFromEvent(e);
    if (!cell) return;
    e.preventDefault();
    if (tool === "area") {
      setDrag({ x0: cell.x, y0: cell.y, x1: cell.x, y1: cell.y });
      // Ohne Capture endet das Ziehen, sobald der Zeiger eine Kachel
      // verlässt — die Kacheln liegen als eigene Elemente darüber.
      (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
      return;
    }
    applyTool(cell.x, cell.y);
  };

  const onPointerMove = (e: React.PointerEvent) => {
    if (!drag) return;
    const cell = cellFromEvent(e);
    if (cell) setDrag((d) => (d ? { ...d, x1: cell.x, y1: cell.y } : d));
  };

  const finishDrag = async () => {
    if (!drag || !plan) return;
    const rect = {
      x: Math.min(drag.x0, drag.x1),
      y: Math.min(drag.y0, drag.y1),
      w: Math.abs(drag.x1 - drag.x0) + 1,
      h: Math.abs(drag.y1 - drag.y0) + 1,
    };
    const target = redrawing;
    setDrag(null);
    setRedrawing(null);

    if (target) {
      await api.putArea({ ...target, ...rect });
    } else {
      const name = await askText("Name des Bereichs", "Bereich");
      if (name === null) return;
      await api.putArea({ planId: plan.id, name: name.trim() || "Bereich", ...rect });
    }
    await open(plan.id);
  };

  const save = async () => {
    if (!plan) return;
    try {
      await api.saveTrackPlan(plan);
      setDirty(false);
      setMessage("Gespeichert.");
      setTimeout(() => setMessage(""), 2000);
      void loadPlans();
    } catch (e) {
      setMessage((e as Error).message);
    }
  };

  const createPlan = async () => {
    const name = await askText("Name des Gleisplans", "Gleisplan");
    if (name === null) return;
    const created = await api.createTrackPlan(name.trim() || "Gleisplan", 32, 18);
    await loadPlans();
    await open(created.id);
  };

  const removePlan = async () => {
    if (!plan) return;
    if (!(await askConfirm(`Gleisplan „${plan.name}" löschen?`, "Alle Kacheln und Bereiche dieses Plans gehen mit.", "Löschen"))) return;
    await api.deleteTrackPlan(plan.id);
    setPlan(null);
    const list = await loadPlans();
    if (list.length > 0) void open(list[0].id);
  };

  // Die Fläche zu verkleinern darf keine Kacheln verschlucken, ohne dass
  // jemand davon weiß.
  const resize = (cols: number, rows: number) => {
    if (!plan) return;
    const lost = plan.tiles.filter((t) => t.x >= cols || t.y >= rows);
    if (lost.length > 0) {
      void askConfirm(
        `${lost.length} Kacheln liegen außerhalb`,
        "Beim Verkleinern gehen sie verloren.",
        "Verkleinern",
      ).then((ok) => {
        if (ok) patchPlan({ cols, rows, tiles: plan.tiles.filter((t) => t.x < cols && t.y < rows) });
      });
      return;
    }
    patchPlan({ cols, rows, tiles: plan.tiles });
  };

  const dragBox = useMemo(() => {
    if (!drag) return null;
    return {
      left: Math.min(drag.x0, drag.x1) * CELL,
      top: Math.min(drag.y0, drag.y1) * CELL,
      width: (Math.abs(drag.x1 - drag.x0) + 1) * CELL,
      height: (Math.abs(drag.y1 - drag.y0) + 1) * CELL,
    };
  }, [drag]);

  return (
    <div className="space-y-4">
      <section className="card">
        <div className="card-row flex-wrap">
          <select
            className="input max-w-56"
            value={plan?.id ?? ""}
            onChange={(e) => void open(Number(e.target.value))}
          >
            {plans.length === 0 && <option value="">— noch kein Gleisplan —</option>}
            {plans.map((p) => (
              <option key={p.id} value={p.id}>
                {p.name}
              </option>
            ))}
          </select>
          <button type="button" className="btn" onClick={createPlan}>
            Neu
          </button>
          {plan && (
            <button type="button" className="btn" onClick={removePlan}>
              Löschen
            </button>
          )}
          <span className="ml-auto flex items-center gap-3">
            {message && <span className="text-sm text-black/60">{message}</span>}
            <button
              type="button"
              className={`btn ${dirty ? "btn-primary" : ""}`}
              disabled={!plan || !dirty}
              onClick={save}
            >
              {dirty ? "Speichern" : "Gespeichert"}
            </button>
          </span>
        </div>

        {plan && (
          <div className="card-row flex-wrap text-sm">
            <span className="font-semibold">Arbeitsfläche</span>
            <label className="flex items-center gap-1">
              Breite
              <input
                type="number"
                min={4}
                max={200}
                value={plan.cols}
                onChange={(e) => resize(Math.max(4, Number(e.target.value)), plan.rows)}
                className="input w-20 text-center"
              />
            </label>
            <label className="flex items-center gap-1">
              Höhe
              <input
                type="number"
                min={3}
                max={120}
                value={plan.rows}
                onChange={(e) => resize(plan.cols, Math.max(3, Number(e.target.value)))}
                className="input w-20 text-center"
              />
            </label>
            <label className="ml-auto flex items-center gap-1">
              Name
              <input
                value={plan.name}
                onChange={(e) => patchPlan({ name: e.target.value })}
                className="input w-48"
              />
            </label>
          </div>
        )}
      </section>

      {!plan ? (
        <p className="hint">Lege einen Gleisplan an, dann erscheint hier das Raster.</p>
      ) : (
        <>
          <section className="card p-3">
            <div className="flex flex-wrap items-center gap-2">
              {TILE_KINDS.map((kind) => (
                <button
                  key={kind}
                  type="button"
                  title={TILE_LABELS[kind]}
                  onClick={() => setTool(kind)}
                  className={`rounded-lg border p-1 ${
                    tool === kind ? "border-lgb-red bg-lgb-red/10" : "border-black/10 bg-white"
                  }`}
                >
                  <TrackTile
                    tile={{ ...blankTile(0, 0, kind, rotation), label: "AB" }}
                    known
                    known2
                    size={30}
                  />
                </button>
              ))}
              <span className="mx-1 h-8 w-px bg-black/10" />
              <button
                type="button"
                className="btn px-3 py-1.5 text-sm"
                onClick={() => setRotation((rotation + 1) & 7)}
                title="Drehung der nächsten Kachel, in Schritten von 45 Grad"
              >
                {rotation * 45}°
              </button>
              {(["rotate", "edit", "erase", "area"] as Tool[]).map((t) => (
                <button
                  key={t}
                  type="button"
                  onClick={() => {
                    setTool(t);
                    if (t !== "area") setRedrawing(null);
                  }}
                  className={`btn px-3 py-1.5 text-sm ${tool === t ? "btn-primary" : ""}`}
                >
                  {t === "rotate" && "Drehen"}
                  {t === "edit" && "Bearbeiten"}
                  {t === "erase" && "Löschen"}
                  {t === "area" && "Bereich"}
                </button>
              ))}
            </div>
            <p className="hint px-0">
              {tool === "area"
                ? redrawing
                  ? `„${redrawing.name}" neu aufziehen: Rahmen über den gewünschten Ausschnitt ziehen.`
                  : "Einen Rahmen über den gewünschten Ausschnitt ziehen, dann den Namen eingeben. Mehrere Bereiche je Plan sind möglich, sie dürfen sich überlappen."
                : tool === "edit"
                  ? "Auf eine Weiche, ein Signal oder einen Entkuppler tippen, um die Adressen zuzuordnen."
                  : tool === "rotate"
                    ? "Auf eine Kachel tippen, um sie um 45 Grad zu drehen."
                    : tool === "erase"
                      ? "Auf eine Kachel tippen, um sie zu entfernen."
                      : "Auf das Raster tippen, um die gewählte Kachel zu setzen."}
            </p>
          </section>

          <section className="card overflow-auto p-3">
            <div
              ref={gridRef}
              onPointerDown={onPointerDown}
              onPointerMove={onPointerMove}
              onPointerUp={() => void finishDrag()}
              onPointerCancel={() => setDrag(null)}
              className="relative touch-none select-none"
              style={{
                width: plan.cols * CELL,
                height: plan.rows * CELL,
                backgroundColor: "#bdbdbd",
                backgroundImage:
                  "linear-gradient(to right, rgba(0,0,0,.12) 1px, transparent 1px), linear-gradient(to bottom, rgba(0,0,0,.12) 1px, transparent 1px)",
                backgroundSize: `${CELL}px ${CELL}px`,
              }}
            >
              {/* Der ganze Plan als eine Zeichnung, in Lagen: erst alle
                  Hintergründe, dann die Bänder, dann die Linien. Je Kachel
                  ein eigenes Bild übermalte an den Ecken das Band der
                  Nachbarkachel. */}
              <svg
                className="pointer-events-none absolute inset-0"
                width={plan.cols * CELL}
                height={plan.rows * CELL}
                viewBox={`0 0 ${plan.cols * 100} ${plan.rows * 100}`}
              >
                {(["base", "band", "line", "extra"] as const).map((layer) => (
                  <g key={layer}>
                    {plan.tiles.map((t) => (
                      <g key={`${t.x}:${t.y}`} transform={`translate(${t.x * 100} ${t.y * 100})`}>
                        <TileShape tile={t} layer={layer} known known2 />
                      </g>
                    ))}
                  </g>
                ))}
                {plan.tiles
                  .filter((t) => needsAddress(t.kind))
                  .map((t) => (
                    <text
                      key={`a${t.x}:${t.y}`}
                      x={t.x * 100 + 96}
                      y={t.y * 100 + 94}
                      textAnchor="end"
                      fontSize="26"
                      fontWeight="700"
                      fill="#ffffffe6"
                    >
                      {t.address || "—"}
                      {needsSecondAddress(t.kind) ? `/${t.address2 || "—"}` : ""}
                    </text>
                  ))}
              </svg>

              {plan.areas.map((a) => (
                <span
                  key={a.id}
                  className="pointer-events-none absolute border-2 border-lgb-red/80"
                  style={{ left: a.x * CELL, top: a.y * CELL, width: a.w * CELL, height: a.h * CELL }}
                >
                  <span className="absolute -top-0.5 left-0.5 bg-lgb-red px-1 text-[10px] font-bold text-white">
                    {a.name}
                  </span>
                </span>
              ))}

              {dragBox && (
                <span
                  className="pointer-events-none absolute border-2 border-dashed border-white bg-white/25"
                  style={dragBox}
                />
              )}
            </div>
          </section>

          <AreaList
            plan={plan}
            redrawing={redrawing}
            onRedraw={(a) => {
              setRedrawing(a);
              setTool("area");
            }}
            onRename={async (a) => {
              const name = await askText("Name des Bereichs", a.name);
              if (name === null) return;
              await api.putArea({ ...a, name: name.trim() || a.name });
              void open(plan.id);
            }}
            onChanged={() => void open(plan.id)}
          />
        </>
      )}

      {dialog}

      {editing && plan && (
        <TileDialog
          tile={editing}
          onClose={() => setEditing(null)}
          onSave={(next) => {
            patchPlan({
              tiles: [...plan.tiles.filter((t) => !(t.x === next.x && t.y === next.y)), next],
            });
            setEditing(null);
          }}
        />
      )}
    </div>
  );
}

function AreaList({
  plan,
  redrawing,
  onRedraw,
  onRename,
  onChanged,
}: {
  plan: TrackPlan;
  redrawing: Area | null;
  onRedraw: (a: Area) => void;
  onRename: (a: Area) => Promise<void>;
  onChanged: () => void;
}) {
  if (plan.areas.length === 0) {
    return (
      <p className="hint">
        Noch keine Bereiche. Mit dem Werkzeug „Bereich" einen Rahmen ziehen — die Fahrpulte
        wählen später genau diese Ausschnitte.
      </p>
    );
  }
  return (
    <section>
      <h2 className="section-title">Bereiche</h2>
      <div className="card">
        {plan.areas.map((a) => (
          <div key={a.id} className="card-row flex-wrap">
            <span className="text-sm font-semibold">{a.name}</span>
            <span className="text-xs text-black/50">
              {a.w} × {a.h} ab {a.x}/{a.y}
            </span>
            <span className="ml-auto flex flex-wrap gap-2">
              <button
                type="button"
                className={`btn px-3 py-1.5 text-sm ${redrawing?.id === a.id ? "btn-primary" : ""}`}
                onClick={() => onRedraw(a)}
              >
                Neu aufziehen
              </button>
              <button
                type="button"
                className="btn px-3 py-1.5 text-sm"
                onClick={() => void onRename(a)}
              >
                Umbenennen
              </button>
              <button
                type="button"
                className="btn px-3 py-1.5 text-sm"
                onClick={async () => {
                  await api.deleteArea(a.id);
                  onChanged();
                }}
              >
                Löschen
              </button>
            </span>
          </div>
        ))}
      </div>
    </section>
  );
}

function TileDialog({
  tile,
  onSave,
  onClose,
}: {
  tile: Tile;
  onSave: (t: Tile) => void;
  onClose: () => void;
}) {
  const [draft, setDraft] = useState<Tile>(tile);
  const addressed = needsAddress(tile.kind);
  const two = needsSecondAddress(tile.kind);

  return (
    <div className="fixed inset-0 z-20 flex items-center justify-center bg-black/40 p-4">
      <div className="card w-full max-w-sm space-y-3 p-4">
        <h2 className="font-bold">
          {TILE_LABELS[tile.kind]} · {tile.x}/{tile.y}
        </h2>

        {addressed && (
          <>
            <label className="block text-sm">
              <span className="font-semibold">{two ? "Adresse Antrieb 1" : "Adresse"}</span>
              <input
                type="number"
                min={1}
                max={128}
                value={draft.address || ""}
                placeholder="1 bis 128"
                onChange={(e) => setDraft({ ...draft, address: Number(e.target.value) })}
                className="input mt-1"
              />
            </label>
            <button
              type="button"
              onClick={() => setDraft({ ...draft, invert: !draft.invert })}
              className={`btn w-full ${draft.invert ? "btn-primary" : ""}`}
            >
              {draft.invert ? "Lage umgedreht" : "Lage normal"}
            </button>
          </>
        )}

        {tile.kind === "uncoupler" && (
          <>
            <label className="flex items-center gap-2 text-sm">
              <input
                type="checkbox"
                checked={!!draft.autoReset}
                onChange={(e) => setDraft({ ...draft, autoReset: e.target.checked })}
              />
              <span className="font-semibold">Automatisch zurückstellen</span>
            </label>
            <label
              className={`flex items-center gap-2 text-sm ${draft.autoReset ? "" : "opacity-50"}`}
            >
              <span>nach</span>
              <input
                type="number"
                min={1}
                max={3600}
                disabled={!draft.autoReset}
                value={draft.resetSeconds || DEFAULT_RESET_SECONDS}
                onChange={(e) =>
                  setDraft({ ...draft, resetSeconds: Math.max(1, Number(e.target.value) || 0) })
                }
                className="input !w-24"
              />
              <span>Sekunden</span>
            </label>
            <p className="hint px-0">
              Gelb im Stellwerk heißt entkuppeln. Zeigt es verkehrt herum, „Lage umgedreht"
              wählen. Den Rückfall übernimmt der Server, auch wenn kein Stellwerk offen ist
              und wenn ein Handy den Entkuppler gestellt hat.
            </p>
          </>
        )}

        {two && (
          <>
            <label className="block text-sm">
              <span className="font-semibold">Adresse Antrieb 2</span>
              <input
                type="number"
                min={1}
                max={128}
                value={draft.address2 || ""}
                placeholder="1 bis 128"
                onChange={(e) => setDraft({ ...draft, address2: Number(e.target.value) })}
                className="input mt-1"
              />
            </label>
            <button
              type="button"
              onClick={() => setDraft({ ...draft, invert2: !draft.invert2 })}
              className={`btn w-full ${draft.invert2 ? "btn-primary" : ""}`}
            >
              {draft.invert2 ? "Lage 2 umgedreht" : "Lage 2 normal"}
            </button>
            <p className="hint px-0">
              Diese Weiche hat zwei Antriebe und damit zwei Adressen. Im Stellwerk lassen sich
              beide einzeln schalten.
            </p>
          </>
        )}

        {tile.kind === "label" && (
          <label className="block text-sm">
            <span className="font-semibold">Beschriftung</span>
            <input
              value={draft.label ?? ""}
              maxLength={4}
              onChange={(e) => setDraft({ ...draft, label: e.target.value })}
              className="input mt-1"
            />
          </label>
        )}

        {!addressed && tile.kind !== "label" && (
          <p className="hint px-0">Diese Kachel ist reine Zeichnung, sie hat nichts zu schalten.</p>
        )}

        <div className="flex gap-2">
          <button type="button" className="btn btn-primary flex-1" onClick={() => onSave(draft)}>
            Übernehmen
          </button>
          <button type="button" className="btn flex-1" onClick={onClose}>
            Abbrechen
          </button>
        </div>
      </div>
    </div>
  );
}
