import type { Tile } from "../lib/track";

/* Der Zeichensatz des Stelltischs.
 *
 * Jede Kachel hat acht Anschlusspunkte auf ihrem Rand, im Uhrzeigersinn ab
 * Osten: die vier Kantenmitten und die vier Ecken. Eine Drehung um 45 Grad
 * ist dann nichts weiter als "jeden Punkt um eins weiterzählen" — und
 * bleibt dadurch im Quadrat. Die Zeichnung selbst zu drehen wäre falsch:
 * die Ecken wanderten dabei aus der Kachel heraus.
 *
 * Gezeichnet wird in zwei Durchgängen: erst alle schwarzen Bänder, dann
 * alle Innenlinien. Andersherum frisst sich das Band eines abzweigenden
 * Strangs in die Linie des geraden — ein Fehler, der auf dem Stelltisch
 * nicht vorkommt, weil dort die Linie durchläuft. */
const P: [number, number][] = [
  [100, 50], // 0  Osten
  [100, 0], //  1  Nordosten
  [50, 0], //   2  Norden
  [0, 0], //    3  Nordwesten
  [0, 50], //   4  Westen
  [0, 100], //  5  Südwesten
  [50, 100], // 6  Süden
  [100, 100], // 7 Südosten
];
const MID: [number, number] = [50, 50];

const CELL = "#bdbdbd";
const GRID = "#00000016";
const BODY = "#141414";
/* Die Innenlinie ist im Ruhezustand grau und gestrichelt: Die Anlage hat
   keine Gleisfreimeldung, und genau so zeichnet der Stelltisch ein Gleis,
   dessen Belegung niemand kennt. Gelb wird sie, wenn eine Fahrstraße
   darüber liegt. */
const IDLE = "#8a8a8a";
const ROUTE = "#f2d64b";
const BAND = 17;
const LINE = 7;
/* Jede Straße wird über pathLength auf dieselbe Länge normiert. Ohne das
   hat eine Schräge das 1,4-fache der Länge einer Geraden, und die Striche
   geraten gegeneinander aus dem Takt.

   Das Muster muss auf beiden Seiten bündig mit einem Strich abschließen,
   sonst stoßen an jeder Kachelgrenze zwei Lücken aufeinander und die Linie
   wirkt zerhackt. 10 an, 5 aus geht genau auf: sechs volle Perioden zu 15
   sind 90, der siebte Strich zu 10 füllt auf 100. Also Strich am Anfang,
   Strich am Ende, und an der Naht trifft Strich auf Strich. */
const DASH = "10 5";
const DASH_LENGTH = 100;

const at = (i: number) => P[((i % 8) + 8) % 8];
const xy = ([x, y]: [number, number]) => `${x} ${y}`;

const through = (a: number) => `M${xy(at(a))} L${xy(at(a + 4))}`;
const bend = (a: number, b: number) => `M${xy(at(a))} L${xy(MID)} L${xy(at(b))}`;

/** Ein Fahrweg in der Kachel. `on` sagt, ob die Innenlinie gezeichnet wird;
 *  bei einer Weiche bleibt der nicht eingestellte Strang schwarz. */
type Road = { d: string; on: boolean };

type Props = {
  tile: Tile;
  branch?: boolean;
  known?: boolean;
  branch2?: boolean;
  known2?: boolean;
  /** Über diese Kachel liegt eine eingestellte Fahrstraße. */
  route?: boolean;
  /* Gezeichnet wird der ganze Plan in Lagen, nicht Kachel für Kachel:
     erst alle Hintergründe, dann alle Bänder, dann alle Linien, dann der
     Beiwerk. Sonst malt der Hintergrund der nächsten Kachel das Band der
     vorigen weg, wo es an einer Ecke übersteht — und genau dort, an den
     45-Grad-Übergängen, riss das Schwarz auf. */
  layer?: "base" | "band" | "line" | "extra";
  size?: number;
  className?: string;
};

export function TileShape({
  tile,
  branch = false,
  known = false,
  branch2 = false,
  known2 = false,
  route = false,
  layer,
}: Props) {
  const r = tile.rotation & 7;
  const thrown = tile.invert ? !branch : branch;
  const thrown2 = tile.invert2 ? !branch2 : branch2;

  // Bahnsteig und Beschriftung sind Flächen, keine Gleise; sie rasten auf
  // Vierteldrehungen ein, weil ein gedrehtes Rechteck sonst überstünde.
  const square = (r & 6) * 45;

  const roads: Road[] = [];
  let extra: React.ReactNode = null;

  switch (tile.kind) {
    case "straight":
      roads.push({ d: through(4 + r), on: true });
      break;
    case "curve":
      roads.push({ d: bend(4 + r, 2 + r), on: true });
      break;
    case "ramp-up":
      roads.push({ d: bend(4 + r, 1 + r), on: true });
      break;
    case "ramp-down":
      roads.push({ d: bend(4 + r, 7 + r), on: true });
      break;

    // Alt gespeicherte Pläne.
    case "diagonal":
      roads.push({ d: through(5 + r), on: true });
      break;
    case "crossing-diagonal":
      roads.push({ d: through(5 + r), on: true }, { d: through(3 + r), on: true });
      break;

    case "crossing":
      roads.push({ d: through(4 + r), on: true }, { d: through(2 + r), on: true });
      break;

    // Der abzweigende Strang läuft von der Einfahrt durch die Mitte zur
    // Ecke. Als Stummel ab der Kachelmitte gezeichnet entstand dort eine
    // Ecke im Schwarz, und die Strichelung brach an der Nahtstelle ab.
    case "turnout-left":
      roads.push(
        { d: through(4 + r), on: known && !thrown },
        { d: bend(4 + r, 1 + r), on: known && thrown },
      );
      break;
    case "turnout-right":
      roads.push(
        { d: through(4 + r), on: known && !thrown },
        { d: bend(4 + r, 7 + r), on: known && thrown },
      );
      break;
    case "turnout-three":
      roads.push(
        { d: through(4 + r), on: known && known2 && !thrown && !thrown2 },
        { d: bend(4 + r, 1 + r), on: known && thrown },
        { d: bend(4 + r, 7 + r), on: known2 && thrown2 },
      );
      break;

    // Kreuzungsweichen kreuzen flach, unter 45 Grad — nicht rechtwinklig.
    // Die beiden durchgehenden Stränge sind die Waagerechte und die
    // Schräge; dazwischen liegen die Verbindungen.
    case "slip-single":
      roads.push(
        { d: through(4 + r), on: known && !thrown },
        { d: through(5 + r), on: true },
        { d: bend(4 + r, 1 + r), on: known && thrown },
      );
      break;
    case "slip-double":
      roads.push(
        { d: through(4 + r), on: known && !thrown },
        { d: through(5 + r), on: known2 && !thrown2 },
        { d: bend(4 + r, 1 + r), on: known && thrown },
        { d: bend(5 + r, 0 + r), on: known2 && thrown2 },
      );
      break;

    case "buffer": {
      const [ex, ey] = at(0 + r);
      const [mx, my] = [MID[0] + (ex - MID[0]) * 0.45, MID[1] + (ey - MID[1]) * 0.45];
      roads.push({ d: `M${xy(at(4 + r))} L${mx} ${my}`, on: true });
      extra = <circle cx={mx} cy={my} r={11} fill={BODY} />;
      break;
    }

    case "signal": {
      const lamp = !known ? "#4a4a4a" : thrown ? "#19a24a" : "#d81f1f";
      const [hx, hy] = at(2 + r);
      roads.push({ d: through(4 + r), on: true });
      extra = (
        <>
          <path d={`M${xy(MID)} L${hx} ${hy}`} stroke={BODY} strokeWidth={8} strokeLinecap="round" />
          <circle cx={hx} cy={hy} r={13} fill={lamp} stroke={BODY} strokeWidth={5} />
        </>
      );
      break;
    }

    // Entkuppler: gebaut wie das Signal, im Kopf ein E. Gelb heißt
    // entkuppeln, grau Ruhe, dunkel unbekannt.
    case "uncoupler": {
      const head = !known ? "#4a4a4a" : thrown ? "#f2d64b" : "#9a9a9a";
      const letter = !known ? "#bdbdbd" : "#141414";
      const [hx, hy] = at(2 + r);
      roads.push({ d: through(4 + r), on: true });
      extra = (
        <>
          <path d={`M${xy(MID)} L${hx} ${hy}`} stroke={BODY} strokeWidth={8} strokeLinecap="round" />
          <circle cx={hx} cy={hy} r={15} fill={head} stroke={BODY} strokeWidth={5} />
          <text
            x={hx}
            y={hy}
            textAnchor="middle"
            dominantBaseline="central"
            fontSize="17"
            fontWeight="800"
            fill={letter}
          >
            E
          </text>
        </>
      );
      break;
    }

    // Gleistaster für Fahrstraßen: ein Gleis mit einem Knopf darauf, wie
    // die Gleistaste des Stelltischs.
    case "route-button":
      roads.push({ d: through(4 + r), on: true });
      extra = (
        <circle cx={50} cy={50} r={14} fill="#111" stroke="#efefef" strokeWidth={4} />
      );
      break;

    case "platform":
      extra = (
        <g transform={`rotate(${square} 50 50)`}>
          <rect x="0" y="22" width="100" height="56" fill="#6f6f6f" />
        </g>
      );
      break;

    case "label":
      break;
  }

  const inner = route ? ROUTE : IDLE;
  const show = (which: NonNullable<Props["layer"]>) => layer === undefined || layer === which;

  return (
    <>
      {show("base") && (
        <>
          <rect width="100" height="100" fill={CELL} />
          <path d="M100 0 V100 M0 100 H100" stroke={GRID} strokeWidth={2} fill="none" />
        </>
      )}

      {show("band") &&
        roads.map((road, i) => (
          <path
            key={`b${i}`}
            d={road.d}
            stroke={BODY}
            strokeWidth={BAND}
            strokeLinecap="butt"
            strokeLinejoin="round"
            fill="none"
          />
        ))}

      {show("line") &&
        roads.map((road, i) =>
          road.on ? (
            <path
              key={`l${i}`}
              d={road.d}
              stroke={inner}
              strokeWidth={LINE}
              pathLength={DASH_LENGTH}
              strokeDasharray={DASH}
              strokeLinecap="butt"
              strokeLinejoin="round"
              fill="none"
            />
          ) : null,
        )}

      {show("extra") && extra}

      {show("extra") && tile.kind === "label" && tile.label && (
        <text
          x="50"
          y="50"
          textAnchor="middle"
          dominantBaseline="central"
          fontSize="26"
          fontWeight="700"
          fill="#111"
        >
          {tile.label.slice(0, 4)}
        </text>
      )}
    </>
  );
}

/** Eine einzelne Kachel mit eigenem Rahmen, für den Baukasten. */
export default function TrackTile({ size = 40, className = "", ...rest }: Props) {
  return (
    <svg
      viewBox="0 0 100 100"
      width={size}
      height={size}
      className={className}
      style={{ display: "block" }}
    >
      <TileShape {...rest} />
    </svg>
  );
}
