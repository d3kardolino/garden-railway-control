import { useEffect, useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { TileShape } from "../components/TrackTile";
import TurnoutIcon from "../components/TurnoutIcon";
import { api } from "../lib/api";
import { busClient, useAppState } from "../lib/bus";
import { controllerName, useRoster } from "../lib/roster";
import {
  TILE_LABELS,
  needsAddress,
  needsSecondAddress,
  type Tile,
  type TrackPlan,
} from "../lib/track";
import { buildRoute } from "../lib/topology";

/** The interlocking as one of the cab's three keys shows it: the slice of a
 *  track diagram that the key points at, scaled to fill the screen. Tapping
 *  a turnout throws it.
 *
 *  The whole area is one drawing rather than a cell per element, so it
 *  scales to any screen without a single pixel of layout arithmetic. */
export default function Interlocking() {
  const params = useParams();
  const navigate = useNavigate();
  const controller = Number(params.id ?? 1);
  const slot = Number(params.area ?? 1);

  const { roster } = useRoster();
  const { turnouts, power, routes } = useAppState();
  const [plan, setPlan] = useState<TrackPlan | null>(null);
  // Eine Weiche mit zwei Antrieben lässt sich nicht mit einem Tipp
  // umstellen — hier wird gefragt, welcher gemeint ist.
  const [choosing, setChoosing] = useState<Tile | null>(null);
  // Angetippte Gleistaster. Ab zwei Punkten entsteht eine Vorschau, die
  // erst auf Knopfdruck wirklich gestellt wird — auf dieser Anlage bewegt
  // ein Fehltipp echte Weichen.
  const [picked, setPicked] = useState<Tile[]>([]);
  const [routeError, setRouteError] = useState("");

  const assigned = roster.controllerAreas?.find(
    (c) => c.controller === controller && c.slot === slot,
  );
  const area = roster.areas?.find((a) => a.id === assigned?.areaId);
  const quarter = (assigned?.rotation ?? 0) & 3;
  const turned = quarter === 1 || quarter === 3;
  // Drehung um den Ursprung, danach zurück in den sichtbaren Bereich
  // geschoben — so bleibt die Zeichnung im Blickfeld.
  const frame = area
    ? [
        "",
        `translate(${area.h * 100} 0) rotate(90)`,
        `translate(${area.w * 100} ${area.h * 100}) rotate(180)`,
        `translate(0 ${area.w * 100}) rotate(270)`,
      ][quarter]
    : "";

  useEffect(() => {
    if (!area) {
      setPlan(null);
      return;
    }
    let live = true;
    void api.trackPlan(area.planId).then((p) => {
      if (live) setPlan(p);
    });
    return () => {
      live = false;
    };
  }, [area]);

  const visible: Tile[] = plan && area
    ? plan.tiles.filter(
        (t) => t.x >= area.x && t.x < area.x + area.w && t.y >= area.y && t.y < area.y + area.h,
      )
    : [];

  const toggle = (addr: number) => {
    if (!addr) return;
    busClient.send({ type: "turnout", addr, branch: !(turnouts[addr]?.branch ?? false) });
  };

  const preview =
    plan && picked.length >= 2 ? buildRoute(plan, picked) : null;
  const previewCells = new Set(
    preview && "route" in preview ? preview.route.cells.map((c) => `${c.x}:${c.y}`) : [],
  );

  // Die Zellen, über die schon eine Fahrstraße liegt — dieselbe Zelle kann
  // nur zu einer gehören, weil sich Fahrstraßen gegenseitig ablösen.
  const litCells = new Map<string, number>();
  for (const r of routes) {
    if (plan && r.planId !== plan.id) continue;
    for (const c of r.cells) litCells.set(`${c.x}:${c.y}`, r.id);
  }

  const setRoute = () => {
    if (!plan || !preview) return;
    if ("error" in preview) {
      setRouteError(preview.error);
      return;
    }
    busClient.send({
      type: "route",
      planId: plan.id,
      cells: preview.route.cells,
      steps: preview.route.steps,
      release: preview.route.release,
    });
    setPicked([]);
    setRouteError("");
  };

  const tap = (t: Tile) => {
    if (t.kind === "route-button") {
      setRouteError("");
      setPicked((p) =>
        p.some((q) => q.x === t.x && q.y === t.y)
          ? p.filter((q) => !(q.x === t.x && q.y === t.y))
          : [...p, t],
      );
      return;
    }
    if (!needsAddress(t.kind)) return;
    if (needsSecondAddress(t.kind) && t.address && t.address2) {
      setChoosing(t);
      return;
    }
    toggle(t.address || t.address2);
  };

  return (
    <div className="flex h-[100dvh] justify-center bg-case sm:p-4">
      <div className="pult-frame flex w-full max-w-[920px] flex-col bg-case sm:px-2 sm:py-1">
        <header className="relative flex items-center px-3 pt-[max(1rem,env(safe-area-inset-top))] pb-2">
          <button
            type="button"
            aria-label="Zurück zum Fahrpult"
            onClick={() => navigate(`/c/${controller}`)}
            className="absolute left-3 top-1/2 flex h-11 w-11 -translate-y-1/2 items-center justify-center text-3xl leading-none text-black/70"
          >
            ×
          </button>
          <span className="mx-14 flex-1 truncate text-center text-[17px] font-semibold">
            {area ? area.name : `Stellwerk ${slot}`}
          </span>
        </header>

        <p className="px-3 pb-2 text-center text-[11px] text-black/55">
          {controllerName(roster, controller)}
          {power?.known && !power.on && " · Zentrale auf STOP"}
        </p>

        <main className="relative flex min-h-0 flex-1 items-center justify-center px-2 pb-[max(0.75rem,env(safe-area-inset-bottom))]">
          {!area ? (
            <div className="flex flex-col items-center gap-3 px-6 text-center">
              <span className="fkey flex h-20 w-20 items-center justify-center">
                <TurnoutIcon className="w-12" />
              </span>
              <p className="text-sm text-black/60">
                Dieser Taste ist noch kein Bereich zugeordnet. Das geschieht in der Einrichtung
                unter Steuerungen, nachdem im Gleisplan ein Rahmen gezogen wurde.
              </p>
            </div>
          ) : visible.length === 0 ? (
            <p className="px-6 text-center text-sm text-black/60">
              Der Bereich „{area.name}" ist noch leer. Im Gleisplan-Editor Kacheln setzen.
            </p>
          ) : (
            <svg
              viewBox={`0 0 ${turned ? area.h * 100 : area.w * 100} ${
                turned ? area.w * 100 : area.h * 100
              }`}
              className="h-auto max-h-full w-full"
              style={{ touchAction: "manipulation" }}
            >
              <rect
                width={turned ? area.h * 100 : area.w * 100}
                height={turned ? area.w * 100 : area.h * 100}
                fill="#bdbdbd"
              />
              {/* Den ganzen Ausschnitt drehen, nicht jede Kachel einzeln:
                  Der Blickwinkel ändert sich, der Gleisplan nicht. */}
              <g transform={frame}>
              {/* Vier Lagen über den ganzen Ausschnitt, nicht Kachel für
                  Kachel: Sonst übermalt der Hintergrund der nächsten Kachel
                  das Band der vorigen, wo es an einer Ecke übersteht. */}
              {(["base", "band", "line", "extra"] as const).map((layer) => (
                <g key={layer}>
                  {visible.map((t) => {
                    const state = t.address ? turnouts[t.address] : undefined;
                    const state2 = t.address2 ? turnouts[t.address2] : undefined;
                    return (
                      <g
                        key={`${t.x}:${t.y}`}
                        transform={`translate(${(t.x - area.x) * 100} ${(t.y - area.y) * 100})`}
                      >
                        <TileShape
                          tile={t}
                          layer={layer}
                          branch={state?.branch ?? false}
                          known={state?.known ?? false}
                          branch2={state2?.branch ?? false}
                          known2={state2?.known ?? false}
                          route={litCells.has(`${t.x}:${t.y}`)}
                        />
                      </g>
                    );
                  })}
                </g>
              ))}

              {/* Beschriftung und Bedienflächen ganz obenauf. */}
              {visible.map((t) => {
                const key = `${t.x}:${t.y}`;
                const isButton = t.kind === "route-button";
                const chosen = picked.some((q) => q.x === t.x && q.y === t.y);
                const switchable =
                  isButton || (needsAddress(t.kind) && (t.address > 0 || t.address2 > 0));
                return (
                  <g
                    key={key}
                    transform={`translate(${(t.x - area.x) * 100} ${(t.y - area.y) * 100})`}
                    onClick={switchable ? () => tap(t) : undefined}
                    style={switchable ? { cursor: "pointer" } : undefined}
                  >
                    {switchable && <rect width="100" height="100" fill="transparent" />}
                    {needsAddress(t.kind) && !isButton && (
                      <text x="94" y="94" textAnchor="end" fontSize="18" fontWeight="700" fill="#ffffffcc">
                        {t.address || "—"}
                        {needsSecondAddress(t.kind) ? `/${t.address2 || "—"}` : ""}
                      </text>
                    )}
                    {previewCells.has(key) && (
                      <rect
                        width="100"
                        height="100"
                        fill="none"
                        stroke="#ffffff"
                        strokeWidth="5"
                        strokeDasharray="12 8"
                      />
                    )}
                    {chosen && (
                      <circle cx="50" cy="50" r="20" fill="none" stroke="#fff" strokeWidth="6" />
                    )}
                  </g>
                );
              })}
              </g>
            </svg>
          )}
        {/* Die Leiste schwebt über dem Plan. Läge sie darunter, schrumpfte
            der Gleisplan in dem Moment, in dem man den ersten Gleistaster
            antippt — mitten in der Bedienung. */}
        {(picked.length > 0 || litCells.size > 0 || routeError) && (
          <div className="pointer-events-none absolute inset-x-0 bottom-0 space-y-2 px-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] pt-1 [&>*]:pointer-events-auto">
            {routeError && <p className="text-center text-xs text-lgb-red">{routeError}</p>}

            {picked.length > 0 && (
              <div className="card flex flex-wrap items-center gap-2 p-2 text-sm">
                <span className="px-1">
                  {picked.length === 1
                    ? "Ziel antippen"
                    : preview && "error" in preview
                      ? preview.error
                      : `Weg über ${preview && "route" in preview ? preview.route.cells.length : 0} Felder, ${
                          preview && "route" in preview ? preview.route.steps.length : 0
                        } Stellbefehle`}
                </span>
                <span className="ml-auto flex gap-2">
                  <button
                    type="button"
                    className="btn btn-primary px-3 py-1.5"
                    disabled={!preview || "error" in preview}
                    onClick={setRoute}
                  >
                    Stellen
                  </button>
                  <button
                    type="button"
                    className="btn px-3 py-1.5"
                    onClick={() => {
                      setPicked([]);
                      setRouteError("");
                    }}
                  >
                    Abbrechen
                  </button>
                </span>
              </div>
            )}

            {routes
              .filter((r) => plan && r.planId === plan.id)
              .map((r, i) => (
                <div key={r.id} className="card flex items-center gap-2 p-2 text-sm">
                  <span className="px-1">
                    Fahrstraße {i + 1} · {r.cells.length} Felder
                  </span>
                  <button
                    type="button"
                    className="btn ml-auto px-3 py-1.5"
                    onClick={() => busClient.send({ type: "routeClear", routeId: r.id })}
                  >
                    Auflösen
                  </button>
                </div>
              ))}
          </div>
        )}
        </main>
      </div>

      {choosing && (
        <div className="fixed inset-0 z-20 flex items-end justify-center bg-black/40 p-4 sm:items-center">
          <div className="card w-full max-w-sm space-y-2 p-4">
            <h2 className="font-bold">
              {TILE_LABELS[choosing.kind]} — welcher Antrieb?
            </h2>
            {[choosing.address, choosing.address2].map((addr, i) =>
              addr ? (
                <button
                  key={addr}
                  type="button"
                  className="btn w-full justify-between"
                  onClick={() => {
                    toggle(addr);
                    setChoosing(null);
                  }}
                >
                  <span>
                    Antrieb {i + 1} · Weiche {addr}
                  </span>
                  <span className="text-black/55">
                    {turnouts[addr]?.known
                      ? turnouts[addr]?.branch
                        ? "liegt abzweigend"
                        : "liegt gerade"
                      : "Lage unbekannt"}
                  </span>
                </button>
              ) : null,
            )}
            <button type="button" className="btn w-full" onClick={() => setChoosing(null)}>
              Abbrechen
            </button>
          </div>
        </div>
      )}
    </div>
  );
}
