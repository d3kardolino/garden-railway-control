import { busClient, useAppState } from "../lib/bus";

/** Go and Stop of the central (telegrams 07 00 81 86 and 07 00 80 87).
 *
 *  The state is only ever what the central confirmed on the bus — there is no
 *  telegram to ask it, and connecting deliberately leaves it alone. Until the
 *  central says something, the app admits that it does not know. */
export default function TrackPower({ compact = false }: { compact?: boolean }) {
  const { power } = useAppState();
  const known = power?.known ?? false;
  const on = power?.on ?? false;
  const tripped = power?.tripped ?? false;

  const label = !known
    ? "Zustand unbekannt"
    : on
      ? "Fahrbetrieb"
      : tripped
        ? "STOP – vermutlich Überlast"
        : "STOP";
  const dot = !known ? "bg-black/30" : on ? "bg-green-500" : "bg-lgb-red";

  if (compact) {
    return (
      <div className="flex items-center gap-1.5 text-sm" title={`Zentrale: ${label}`}>
        <span className={`inline-block h-3 w-3 rounded-full ${dot}`} />
        <span className="hidden sm:inline">{label}</span>
      </div>
    );
  }

  return (
    <div className="space-y-2">
      <div className="flex flex-wrap items-center gap-3">
        <span className="flex items-center gap-2 text-sm font-semibold">
          <span className={`inline-block h-3 w-3 rounded-full ${dot}`} />
          Zentrale: {label}
        </span>
        <div className="segment ml-auto w-44">
          <button type="button" aria-pressed={known && on} onClick={() => busClient.send({ type: "power", on: true })}>
            Go
          </button>
          <button type="button" aria-pressed={known && !on} onClick={() => busClient.send({ type: "power", on: false })}>
            STOP
          </button>
        </div>
      </div>
      {!known && (
        <p className="hint">Die Zentrale meldet ihren Zustand erst, wenn er sich ändert.</p>
      )}
      {tripped && (
        <p className="hint text-lgb-red">
          Die Zentrale ist unmittelbar nach dem Einschalten wieder abgefallen – das sieht nach
          Kurzschluss oder Überlast aus. Erst die Ursache suchen, dann erneut auf Go.
        </p>
      )}
    </div>
  );
}
