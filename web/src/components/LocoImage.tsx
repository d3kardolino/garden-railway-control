import type { RosterImage } from "../lib/types";
import { imageUrl } from "../lib/roster";

/** The LGB catalogue silhouettes are tiny — 48 pixels tall, straight from the
 *  central station's display. Scaling those smoothly turns them to mush, so
 *  anything that small is rendered with hard pixel edges; real photographs
 *  are scaled normally. */
export default function LocoImage({
  image,
  className = "",
  alt = "",
}: {
  image?: RosterImage;
  className?: string;
  alt?: string;
}) {
  if (!image) {
    return (
      <div
        className={`flex items-center justify-center rounded-md border border-dashed border-panel-edge text-xs text-black/40 ${className}`}
      >
        kein Bild
      </div>
    );
  }
  const pixelated = image.height <= 64;
  return (
    <img
      src={imageUrl(image.id)}
      alt={alt || image.label}
      className={`object-contain ${className}`}
      style={pixelated ? { imageRendering: "pixelated" } : undefined}
    />
  );
}
