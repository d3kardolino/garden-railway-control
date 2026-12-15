import type { RosterImage } from "../lib/types";
import { imageUrl } from "../lib/roster";

/** Lokbilder in einer Reihe, alle auf dieselbe Höhe gebracht.
 *
 *  Die Katalogbilder sind unterschiedlich hoch und breit. In einen festen
 *  Kasten eingepasst, fiel deshalb jedes anders groß aus. Hier bekommt
 *  jedes Bild einen Anteil an der Breite, der seinem Seitenverhältnis
 *  entspricht — dann sind zwangsläufig alle gleich hoch, und wird der Platz
 *  knapp, schrumpfen sie gemeinsam statt einzeln. */
export default function LocoStrip({
  images,
  height = 44,
}: {
  images: (RosterImage | undefined)[];
  height?: number;
}) {
  const aspect = (img?: RosterImage) =>
    img && img.width > 0 && img.height > 0 ? img.width / img.height : 2;
  const total = images.reduce((sum, img) => sum + aspect(img), 0);

  return (
    <span
      className="flex min-w-0 items-end"
      style={{ flex: `0 1 ${Math.round(total * height)}px`, maxWidth: Math.round(total * height) }}
    >
      {images.map((img, i) => (
        <span key={img?.id ?? `leer-${i}`} className="min-w-0" style={{ flex: `${aspect(img)} 1 0%` }}>
          {img ? (
            <img
              src={imageUrl(img.id)}
              alt={img.label}
              className="block h-auto w-full"
              style={img.height <= 64 ? { imageRendering: "pixelated" } : undefined}
            />
          ) : (
            <span
              className="flex w-full items-center justify-center rounded-md border border-dashed border-panel-edge text-[10px] text-black/40"
              style={{ aspectRatio: "2 / 1" }}
            >
              kein Bild
            </span>
          )}
        </span>
      ))}
    </span>
  );
}
