import LocoImage from "./LocoImage";
import { locoImage, sortedLocos } from "../lib/roster";
import type { Loco, Roster } from "../lib/types";

/** Any loco can be picked, even one somebody else is working — that is how
 *  the universal handheld behaves, where an occupied address goes into the
 *  display and only the red lamp stays dark. The list says who holds what,
 *  so the dark lamp afterwards is no surprise. When coupling, `unavailable`
 *  greys out every engine that is not in the train's own state. */
export default function LocoPicker({
  roster,
  locos,
  controller,
  selected,
  title,
  notice,
  unavailable,
  onPick,
  onClose,
}: {
  roster: Roster;
  locos: Record<number, Loco>;
  controller: number;
  selected: number[];
  title: string;
  /** A line above the list, for why nothing or little can be picked. */
  notice?: string;
  /** Why a loco cannot be picked right now, or null if it can. Coupling
   *  uses it: only an engine in the train's own state may join. */
  unavailable?: (addr: number) => string | null;
  onPick: (addr: number) => void;
  onClose: () => void;
}) {
  const entries = sortedLocos(roster);

  return (
    <div className="fixed inset-0 z-20 flex items-end justify-center bg-black/40 p-0 sm:items-center sm:p-4">
      <div className="card max-h-[85vh] w-full max-w-2xl overflow-auto p-4">
        <div className="mb-3 flex items-center justify-between">
          <h2 className="font-bold">{title}</h2>
          <button type="button" className="btn px-3 py-1.5 text-sm" onClick={onClose}>
            Schließen
          </button>
        </div>

        {notice && (
          <p className="mb-3 rounded border border-lgb-red bg-white px-2 py-1.5 text-sm text-lgb-red">
            {notice}
          </p>
        )}

        {entries.length === 0 ? (
          <p className="text-sm text-black/60">
            Noch keine Loks angelegt. Das geht unter Einrichtung · Loks.
          </p>
        ) : (
          <ul className="grid gap-2 sm:grid-cols-2">
            {entries.map((entry) => {
              const live = locos[entry.addr];
              const owner = live?.owner;
              const mine = owner?.kind === "controller" && owner.controller === controller;
              const taken = owner && owner.kind !== "none" && !mine;
              const already = selected.includes(entry.addr);
              const reason = already ? null : (unavailable?.(entry.addr) ?? null);
              return (
                <li key={entry.addr}>
                  <button
                    type="button"
                    disabled={already || reason !== null}
                    onClick={() => onPick(entry.addr)}
                    className="btn flex w-full items-center gap-3 p-2 text-left disabled:opacity-45"
                  >
                    <LocoImage image={locoImage(roster, entry.addr)} className="h-10 w-20" />
                    <span className="min-w-0 flex-1">
                      <span className="block truncate font-semibold">{entry.name}</span>
                      <span className="block text-xs font-normal text-black/55">
                        Adresse {entry.addr}
                        {already && " · schon in der Traktion"}
                        {reason && ` · ${reason}`}
                        {taken && (
                          <span className="text-lgb-red">
                            {owner?.kind === "handheld"
                              ? " · am Handy"
                              : ` · Steuerung ${owner?.controller}`}
                          </span>
                        )}
                      </span>
                    </span>
                  </button>
                </li>
              );
            })}
          </ul>
        )}
      </div>
    </div>
  );
}
