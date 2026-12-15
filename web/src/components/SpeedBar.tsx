/** The regulator as a signed axis, the way the handheld's arrow keys work:
 *  zero in the middle, forward to the right, reverse to the left. Tapping a
 *  segment jumps straight to that step. */
export default function SpeedBar({
  signed,
  steps,
  disabled,
  onPick,
}: {
  signed: number;
  steps: number;
  disabled?: boolean;
  onPick: (signed: number) => void;
}) {
  const half = (dir: -1 | 1) =>
    Array.from({ length: steps }, (_, i) => i + 1)
      .map((n) => n * dir)
      .sort((a, b) => (dir === -1 ? a - b : a - b));

  const seg = (value: number) => {
    const active = value < 0 ? signed <= value : signed >= value;
    const colour =
      value < 0
        ? active
          ? "bg-lgb-red border-lgb-red-dark"
          : "bg-black/5 border-black/10"
        : active
          ? "bg-go border-go-dark"
          : "bg-black/5 border-black/10";
    return (
      <button
        key={value}
        type="button"
        disabled={disabled}
        aria-label={`Fahrstufe ${Math.abs(value)} ${value < 0 ? "rückwärts" : "vorwärts"}`}
        onClick={() => onPick(value)}
        className={`h-full flex-1 rounded-[2px] border disabled:opacity-40 ${colour}`}
        style={{ minWidth: 0 }}
      />
    );
  };

  return (
    <div className="flex h-9 items-stretch gap-[2px]" role="group" aria-label="Fahrregler">
      {half(-1).map(seg)}
      <button
        type="button"
        disabled={disabled}
        aria-label="Halt"
        onClick={() => onPick(0)}
        className={`h-full w-3 shrink-0 rounded-[2px] border ${
          signed === 0 ? "border-black bg-black" : "border-black/30 bg-black/20"
        } disabled:opacity-40`}
      />
      {half(1).map(seg)}
    </div>
  );
}
