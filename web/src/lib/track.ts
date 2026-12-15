/* Die Geometrie des Rasters
 *
 * Ein Gleis läuft auf der Mittellinie seiner Kachel. Der abzweigende Strang
 * einer Weiche verlässt sie unter 45 Grad und endet in einer Ecke — also
 * genau dort, wo vier Kacheln zusammenstoßen. Fortgesetzt wird er in der
 * diagonal benachbarten Kachel: entweder mit einer Rampe, die von der Ecke
 * auf die Mittellinie der Nachbarzeile führt, oder mit einer vollen
 * Diagonale von Ecke zu Ecke, wenn es noch eine Zeile weiter gehen soll.
 *
 * Eine Verbindung zwischen zwei benachbarten Gleisen braucht damit genau
 * zwei Kacheln: Weiche, dann Rampe. Ohne diese beiden Teile endete der
 * Abzweig im Nichts — der erste Entwurf hatte nur einen Viertelkreis, mit
 * dem sich kein Bahnhof zeichnen ließ. */
export const TILE_KINDS = [
  "straight",
  "curve",
  "ramp-up",
  "ramp-down",
  "turnout-left",
  "turnout-right",
  "turnout-three",
  "crossing",
  "slip-single",
  "slip-double",
  "signal",
  "uncoupler",
  "route-button",
  "buffer",
  "platform",
  "label",
] as const;

/** Nur noch zum Anzeigen alter Pläne; im Baukasten stehen sie nicht mehr,
 *  weil die Gerade und die Kreuzung eine Drehstufe weiter dasselbe sind. */
export const LEGACY_KINDS = ["diagonal", "crossing-diagonal"] as const;

export type TileKind = (typeof TILE_KINDS)[number] | (typeof LEGACY_KINDS)[number];

export type Tile = {
  x: number;
  y: number;
  kind: TileKind;
  /** Achtel einer vollen Drehung: 0 bis 7, also Schritte von 45 Grad. */
  rotation: number;
  address: number;
  invert: boolean;
  /** Zweiter Antrieb bei Dreiweg- und Kreuzungsweichen. */
  address2: number;
  invert2: boolean;
  label?: string;
  /** Entkuppler: nach resetSeconds von selbst zurück in Ruhe. */
  autoReset?: boolean;
  resetSeconds?: number;
};

/** So lange bleibt ein Entkuppler oben, wenn nichts anderes eingestellt ist. */
export const DEFAULT_RESET_SECONDS = 30;

export type Area = {
  id: number;
  planId: number;
  name: string;
  x: number;
  y: number;
  w: number;
  h: number;
};

export type TrackPlan = {
  id: number;
  name: string;
  cols: number;
  rows: number;
  tiles: Tile[];
  areas: Area[];
};

export type ControllerArea = {
  controller: number;
  slot: number;
  areaId: number;
  /** Vierteldrehungen, mit denen dieses Fahrpult den Ausschnitt zeigt. */
  rotation: number;
};

/** Only these are worth an address: the rest is scenery. */
export function needsAddress(kind: TileKind) {
  return (
    kind === "turnout-left" ||
    kind === "turnout-right" ||
    kind === "signal" ||
    kind === "uncoupler" ||
    needsSecondAddress(kind)
  );
}

/** Dreiwegweichen und Kreuzungsweichen haben zwei Antriebe. */
export function needsSecondAddress(kind: TileKind) {
  return kind === "turnout-three" || kind === "slip-single" || kind === "slip-double";
}

export const TILE_LABELS: Record<TileKind, string> = {
  straight: "Gerade",
  curve: "Bogen",
  "ramp-up": "Rampe aufwärts",
  "ramp-down": "Rampe abwärts",
  "turnout-left": "Weiche links",
  "turnout-right": "Weiche rechts",
  "turnout-three": "Dreiwegweiche",
  crossing: "Kreuzung",
  "slip-single": "Kreuzungsweiche",
  "slip-double": "Doppelte Kreuzungsweiche",
  signal: "Signal",
  uncoupler: "Entkuppler",
  "route-button": "Gleistaster",
  buffer: "Prellbock",
  platform: "Bahnsteig",
  label: "Beschriftung",
  diagonal: "Schräge",
  "crossing-diagonal": "Kreuzung schräg",
};

export function tileAt(tiles: Tile[], x: number, y: number) {
  return tiles.find((t) => t.x === x && t.y === y);
}

export function emptyPlan(): TrackPlan {
  return { id: 0, name: "", cols: 0, rows: 0, tiles: [], areas: [] };
}
