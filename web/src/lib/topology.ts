import type { Tile, TrackPlan } from "./track";

/* Wegsuche im Gleisplan.
 *
 * Jede Kachel beschreibt ihre Fahrwege als Paare von Anschlusspunkten —
 * dieselben acht Punkte, mit denen auch gezeichnet wird. Zwei benachbarte
 * Kacheln teilen sich einen Punkt genau dann, wenn er in Weltkoordinaten
 * auf derselben Stelle liegt. Damit wird der Plan zu einem Graphen, und
 * eine Fahrstraße ist ein Weg darin.
 *
 * Jeder Fahrweg kann Bedingungen tragen: "Antrieb 1 muss abzweigend
 * liegen". Die Summe der Bedingungen entlang des Weges ist die Liste der
 * Stellbefehle. Verlangt ein Weg dieselbe Weiche in beiden Lagen, ist er
 * ungültig — das kann vorkommen, wenn ein Gleis sich selbst kreuzt. */

/** Eine Bedingung an einen Antrieb der Kachel. */
type Req = { drive: 1 | 2; branch: boolean };

/** Ein Fahrweg innerhalb einer Kachel: von Anschlusspunkt a nach b. */
type Road = { a: number; b: number; reqs: Req[] };

const ROADS: Record<string, Road[]> = {
  straight: [{ a: 4, b: 0, reqs: [] }],
  curve: [{ a: 4, b: 2, reqs: [] }],
  "ramp-up": [{ a: 4, b: 1, reqs: [] }],
  "ramp-down": [{ a: 4, b: 7, reqs: [] }],
  diagonal: [{ a: 5, b: 1, reqs: [] }],
  "crossing-diagonal": [
    { a: 5, b: 1, reqs: [] },
    { a: 3, b: 7, reqs: [] },
  ],
  crossing: [
    { a: 4, b: 0, reqs: [] },
    { a: 2, b: 6, reqs: [] },
  ],
  "turnout-left": [
    { a: 4, b: 0, reqs: [{ drive: 1, branch: false }] },
    { a: 4, b: 1, reqs: [{ drive: 1, branch: true }] },
  ],
  "turnout-right": [
    { a: 4, b: 0, reqs: [{ drive: 1, branch: false }] },
    { a: 4, b: 7, reqs: [{ drive: 1, branch: true }] },
  ],
  // Geradeaus liegt die Dreiwegweiche nur, wenn beide Antriebe in
  // Grundstellung sind.
  "turnout-three": [
    {
      a: 4,
      b: 0,
      reqs: [
        { drive: 1, branch: false },
        { drive: 2, branch: false },
      ],
    },
    { a: 4, b: 1, reqs: [{ drive: 1, branch: true }] },
    { a: 4, b: 7, reqs: [{ drive: 2, branch: true }] },
  ],
  "slip-single": [
    { a: 4, b: 0, reqs: [{ drive: 1, branch: false }] },
    { a: 5, b: 1, reqs: [] },
    { a: 4, b: 1, reqs: [{ drive: 1, branch: true }] },
  ],
  "slip-double": [
    { a: 4, b: 0, reqs: [{ drive: 1, branch: false }] },
    { a: 5, b: 1, reqs: [{ drive: 2, branch: false }] },
    { a: 4, b: 1, reqs: [{ drive: 1, branch: true }] },
    { a: 5, b: 0, reqs: [{ drive: 2, branch: true }] },
  ],
  signal: [{ a: 4, b: 0, reqs: [] }],
  // Ein Entkuppler ist für die Fahrstraße ein Stück Gerade: Sie führt über
  // ihn hinweg, stellt ihn aber nicht.
  uncoupler: [{ a: 4, b: 0, reqs: [] }],
  "route-button": [{ a: 4, b: 0, reqs: [] }],
  // Ein Prellbock ist das Ende; durch ihn führt kein Weg.
  buffer: [],
  platform: [],
  label: [],
};

/** Anschlusspunkt einer Kachel in Weltkoordinaten, verdoppelt, damit auch
 *  die Kantenmitten ganzzahlig bleiben. */
function node(x: number, y: number, p: number): string {
  const d: [number, number][] = [
    [2, 1],
    [2, 0],
    [1, 0],
    [0, 0],
    [0, 1],
    [0, 2],
    [1, 2],
    [2, 2],
  ];
  const [dx, dy] = d[((p % 8) + 8) % 8];
  return `${2 * x + dx}:${2 * y + dy}`;
}

export type Switch = { addr: number; branch: boolean };

export type RoutePath = {
  cells: { x: number; y: number }[];
  /** Weichen und Signale in der Reihenfolge des Weges. */
  steps: Switch[];
  /** Was beim Auflösen zurückgestellt wird: die Signale auf Halt. */
  release: Switch[];
};

type Edge = { to: string; tile: Tile; reqs: Req[] };

function buildGraph(plan: TrackPlan) {
  const graph = new Map<string, Edge[]>();
  const add = (from: string, edge: Edge) => {
    const list = graph.get(from);
    if (list) list.push(edge);
    else graph.set(from, [edge]);
  };
  for (const tile of plan.tiles) {
    const r = tile.rotation & 7;
    for (const road of ROADS[tile.kind] ?? []) {
      const a = node(tile.x, tile.y, road.a + r);
      const b = node(tile.x, tile.y, road.b + r);
      add(a, { to: b, tile, reqs: road.reqs });
      add(b, { to: a, tile, reqs: road.reqs });
    }
  }
  return graph;
}

/** Die Anschlusspunkte, über die eine Kachel betreten werden kann. */
function endpointsOf(tile: Tile): string[] {
  const r = tile.rotation & 7;
  const out = new Set<string>();
  for (const road of ROADS[tile.kind] ?? []) {
    out.add(node(tile.x, tile.y, road.a + r));
    out.add(node(tile.x, tile.y, road.b + r));
  }
  return [...out];
}

/** Die rohe Lage, die ans Telegramm geht. Das Umkehr-Häkchen dreht nur die
 *  Anzeige, nicht den Draht — also hier zurückrechnen. */
function raw(tile: Tile, drive: 1 | 2, shown: boolean) {
  const inverted = drive === 1 ? tile.invert : tile.invert2;
  return inverted ? !shown : shown;
}

function addressOf(tile: Tile, drive: 1 | 2) {
  return drive === 1 ? tile.address : tile.address2;
}

/** Kürzester Weg zwischen zwei Kacheln. Breitensuche: Alle Fahrwege sind
 *  gleich lang zu befahren, es zählt nur, wie viele Kacheln dazwischen
 *  liegen. */
function leg(plan: TrackPlan, from: Tile, to: Tile) {
  const graph = buildGraph(plan);
  const goal = new Set(endpointsOf(to));
  const prev = new Map<string, { node: string; edge: Edge }>();
  const seen = new Set<string>();
  const queue: string[] = [];

  for (const start of endpointsOf(from)) {
    seen.add(start);
    queue.push(start);
  }

  let hit: string | null = null;
  while (queue.length > 0 && hit === null) {
    const here = queue.shift()!;
    for (const edge of graph.get(here) ?? []) {
      if (seen.has(edge.to)) continue;
      seen.add(edge.to);
      prev.set(edge.to, { node: here, edge });
      // Das Ziel ist erreicht, sobald eine Kante in der Zielkachel endet.
      if (goal.has(edge.to) && edge.tile.x === to.x && edge.tile.y === to.y) {
        hit = edge.to;
        break;
      }
      queue.push(edge.to);
    }
  }
  if (hit === null) return null;

  const edges: Edge[] = [];
  let at = hit;
  while (prev.has(at)) {
    const step = prev.get(at)!;
    edges.push(step.edge);
    at = step.node;
  }
  edges.reverse();
  return edges;
}

/** Baut die Fahrstraße über die angetippten Taster. Liefert null, wenn
 *  kein Weg existiert, und einen Fehlertext, wenn er sich widerspricht. */
export function buildRoute(
  plan: TrackPlan,
  points: Tile[],
): { route: RoutePath } | { error: string } {
  if (points.length < 2) return { error: "Mindestens zwei Gleistaster antippen." };

  const edges: Edge[] = [];
  for (let i = 0; i + 1 < points.length; i++) {
    const part = leg(plan, points[i], points[i + 1]);
    if (!part) {
      return { error: `Zwischen Taster ${i + 1} und ${i + 2} führt kein Gleis entlang.` };
    }
    edges.push(...part);
  }

  const cells: { x: number; y: number }[] = [];
  const seenCell = new Set<string>();
  const wanted = new Map<number, boolean>();
  const steps: Switch[] = [];
  const release: Switch[] = [];

  const note = (addr: number, branch: boolean, label: string) => {
    if (!addr) return null;
    const already = wanted.get(addr);
    if (already !== undefined && already !== branch) {
      return `${label} ${addr} müsste zugleich gerade und abzweigend liegen.`;
    }
    if (already === undefined) {
      wanted.set(addr, branch);
      steps.push({ addr, branch });
    }
    return null;
  };

  for (const edge of edges) {
    const t = edge.tile;
    const key = `${t.x}:${t.y}`;
    if (!seenCell.has(key)) {
      seenCell.add(key);
      cells.push({ x: t.x, y: t.y });
    }
    for (const req of edge.reqs) {
      const addr = addressOf(t, req.drive);
      const clash = note(addr, raw(t, req.drive, req.branch), "Weiche");
      if (clash) return { error: clash };
    }
    // Signale auf dem Weg gehen auf Fahrt und beim Auflösen zurück.
    if (t.kind === "signal" && t.address) {
      const clash = note(t.address, raw(t, 1, true), "Signal");
      if (clash) return { error: clash };
      release.push({ addr: t.address, branch: raw(t, 1, false) });
    }
  }

  return { route: { cells, steps, release } };
}

/** Die Gleistaster eines Plans. */
export function routeButtons(plan: TrackPlan) {
  return plan.tiles.filter((t) => t.kind === "route-button");
}
