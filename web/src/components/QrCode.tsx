import qrcode from "qrcode-generator";

/** Ein QR-Code als SVG. Erzeugt wird er im Browser, damit der Server
 *  nichts davon wissen muss und das Bild bei jeder Größe scharf bleibt. */
export default function QrCode({ text, size = 240 }: { text: string; size?: number }) {
  // Typ 0 heißt: die kleinste Fassung wählen, die den Text fasst.
  // Fehlerkorrektur M ist der übliche Kompromiss — er verkraftet einen
  // Fingerabdruck auf dem Bildschirm, ohne das Muster unnötig zu verdichten.
  const qr = qrcode(0, "M");
  qr.addData(text);
  qr.make();

  const count = qr.getModuleCount();
  const quiet = 4; // Die Norm verlangt vier Module Rand, sonst findet die Kamera den Code nicht.
  const span = count + quiet * 2;

  const parts: string[] = [];
  for (let row = 0; row < count; row++) {
    for (let col = 0; col < count; col++) {
      if (qr.isDark(row, col)) {
        parts.push(`M${col + quiet} ${row + quiet}h1v1h-1z`);
      }
    }
  }

  return (
    <svg
      viewBox={`0 0 ${span} ${span}`}
      width={size}
      height={size}
      role="img"
      aria-label={`QR-Code für ${text}`}
      shapeRendering="crispEdges"
    >
      <rect width={span} height={span} fill="#fff" />
      <path d={parts.join("")} fill="#111" />
    </svg>
  );
}
