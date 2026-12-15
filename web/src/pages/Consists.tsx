import { useState } from "react";
import LocoImage from "../components/LocoImage";
import { locoImage, locoName, sortedLocos, useRoster } from "../lib/roster";
import type { Consist, Member } from "../lib/types";

const blank: Consist = { id: 0, name: "", members: [] };

/** The MZS keeps a handful of double headers of its own. This list is how the
 *  app learns which they are, so the cab can mark a combination the central
 *  already knows instead of treating every pairing as improvised. */
export default function Consists() {
  const { roster, reload } = useRoster();
  const [draft, setDraft] = useState<Consist | null>(null);
  const [error, setError] = useState("");

  const save = async () => {
    if (!draft) return;
    setError("");
    const res = await fetch("/api/consists", {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ ...draft, name: draft.name.trim() || "Doppeltraktion" }),
    });
    if (!res.ok) {
      setError(((await res.json()) as { error?: string }).error ?? "Fehler");
      return;
    }
    setDraft(null);
    reload();
  };

  const remove = async (id: number) => {
    await fetch(`/api/consists/${id}`, { method: "DELETE" });
    reload();
  };

  const toggleMember = (addr: number) => {
    if (!draft) return;
    const has = draft.members.some((m) => m.addr === addr);
    setDraft({
      ...draft,
      members: has
        ? draft.members.filter((m) => m.addr !== addr)
        : [...draft.members, { addr, invert: false }],
    });
  };

  const toggleInvert = (addr: number) => {
    if (!draft) return;
    setDraft({
      ...draft,
      members: draft.members.map((m) => (m.addr === addr ? { ...m, invert: !m.invert } : m)),
    });
  };

  const memberOf = (list: Member[], addr: number) => list.find((m) => m.addr === addr);

  return (
    <div className="space-y-4">

      <p className="hint">
        Trägst du sie hier ein, erkennt das Fahrpult eine passende Kombination und zeigt sie an.
        Gefahren wird ohnehin in Software: die App schickt jeder Lok ihren eigenen Fahrbefehl.
      </p>

      <section className="card divide-y divide-black/10">
        {roster.consists.length === 0 && (
          <p className="p-4 text-sm text-black/60">Noch keine Doppeltraktion eingetragen.</p>
        )}
        {roster.consists.map((c) => (
          <div key={c.id} className="flex flex-wrap items-center gap-3 p-3">
            <span className="min-w-32 font-semibold">{c.name}</span>
            <span className="flex flex-wrap items-center gap-2">
              {c.members.map((m) => (
                <span key={m.addr} className="flex items-center gap-1 text-sm">
                  <LocoImage image={locoImage(roster, m.addr)} className="h-8 w-16" />
                  {locoName(roster, m.addr)}
                  {m.invert && <span className="text-black/55">(umgekehrt)</span>}
                </span>
              ))}
            </span>
            {c.slot != null && (
              <span className="rounded bg-black/10 px-2 py-0.5 text-xs">Platz {c.slot}</span>
            )}
            <span className="ml-auto flex gap-2">
              <button type="button" className="btn px-3 py-1.5 text-sm" onClick={() => setDraft(c)}>
                Bearbeiten
              </button>
              <button
                type="button"
                className="btn px-3 py-1.5 text-sm"
                onClick={() => void remove(c.id)}
              >
                Löschen
              </button>
            </span>
          </div>
        ))}
      </section>

      {!draft && (
        <button type="button" className="btn px-4 py-2" onClick={() => setDraft({ ...blank })}>
          Neue Doppeltraktion
        </button>
      )}

      {draft && (
        <section className="card space-y-3 p-4">
          <h2 className="font-bold">{draft.id ? "Doppeltraktion bearbeiten" : "Neue Doppeltraktion"}</h2>
          <div className="flex flex-wrap gap-3">
            <label className="text-sm">
              <span className="font-semibold">Name</span>
              <input
                value={draft.name}
                onChange={(e) => setDraft({ ...draft, name: e.target.value })}
                className="ml-2 input"
              />
            </label>
            <label className="text-sm">
              <span className="font-semibold">Platz in der Zentrale</span>
              <input
                type="number"
                min={1}
                value={draft.slot ?? ""}
                placeholder="—"
                onChange={(e) =>
                  setDraft({
                    ...draft,
                    slot: e.target.value === "" ? undefined : Number(e.target.value),
                  })
                }
                className="ml-2 w-20 input"
              />
            </label>
          </div>

          <p className="text-sm font-semibold">Loks</p>
          <ul className="grid gap-2 sm:grid-cols-2">
            {sortedLocos(roster).map((l) => {
              const m = memberOf(draft.members, l.addr);
              return (
                <li key={l.addr} className="flex items-center gap-2">
                  <button
                    type="button"
                    onClick={() => toggleMember(l.addr)}
                    className={`btn flex min-w-0 flex-1 items-center gap-2 p-2 text-left ${m ? "btn-primary" : ""}`}
                  >
                    <LocoImage image={locoImage(roster, l.addr)} className="h-8 w-16 shrink-0" />
                    <span className="min-w-0 truncate text-sm">
                      {l.name} <span className="font-normal opacity-70">· {l.addr}</span>
                    </span>
                  </button>
                  {m && (
                    <button
                      type="button"
                      onClick={() => toggleInvert(l.addr)}
                      className={`btn px-2 py-1 text-xs ${m.invert ? "btn-primary" : ""}`}
                    >
                      umgekehrt
                    </button>
                  )}
                </li>
              );
            })}
          </ul>

          {error && <p className="text-sm text-lgb-red">{error}</p>}
          <div className="flex gap-2">
            <button type="button" className="btn btn-primary px-4 py-2" onClick={() => void save()}>
              Speichern
            </button>
            <button type="button" className="btn px-4 py-2" onClick={() => setDraft(null)}>
              Abbrechen
            </button>
          </div>
        </section>
      )}
    </div>
  );
}
