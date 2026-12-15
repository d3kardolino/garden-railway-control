import { useState } from "react";
import { api } from "../lib/api";
import { useRoster } from "../lib/roster";

/** The five cabs can be named after where they are used — "Garten",
 *  "Bahnhof" — so the start screen says something more useful than a digit.
 *  An empty field falls back to the plain number. */
export default function Controllers() {
  const { roster, reload } = useRoster();
  const [drafts, setDrafts] = useState<Record<number, string>>({});

  const save = async (id: number, name: string) => {
    await fetch(`/api/controllers/${id}`, {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ name }),
    });
    reload();
  };

  return (
    <section className="space-y-2">
      <p className="hint">
        Benenne die fünf Fahrpulte nach dem Ort, an dem sie benutzt werden. Der Name steht auf
        der Startseite und im Fahrpult über dem Display.
      </p>
      <div className="card">
        {[1, 2, 3, 4, 5].map((id) => {
          const stored = roster.controllers?.find((c) => c.id === id)?.name ?? "";
          const value = drafts[id] ?? stored;
          return (
            <div key={id} className="card-row flex-wrap">
              <span className="w-6 text-right font-mono text-sm font-bold">{id}</span>
              <input
                className="input max-w-56"
                value={value}
                placeholder={`Steuerung ${id}`}
                onChange={(e) => setDrafts({ ...drafts, [id]: e.target.value })}
                onBlur={() => {
                  if (drafts[id] === undefined) return;
                  void save(id, drafts[id].trim());
                  setDrafts((d) => {
                    const { [id]: _drop, ...rest } = d;
                    return rest;
                  });
                }}
              />
              {/* The three interlocking keys of this cab, each pointing at
                  an area of a track diagram. */}
              <span className="ml-auto flex flex-wrap items-center gap-2">
                {[1, 2, 3].map((slot) => {
                  const assigned = roster.controllerAreas?.find(
                    (c) => c.controller === id && c.slot === slot,
                  );
                  const areaId = assigned?.areaId ?? 0;
                  const rotation = assigned?.rotation ?? 0;
                  return (
                    <span key={slot} className="flex items-center gap-1">
                      <select
                        className="input w-36 text-sm"
                        value={areaId}
                        title={`Stellwerkstaste ${slot}`}
                        onChange={async (e) => {
                          await api.putControllerArea(id, slot, Number(e.target.value), rotation);
                          reload();
                        }}
                      >
                        <option value={0}>Taste {slot}: —</option>
                        {roster.areas?.map((a) => (
                          <option key={a.id} value={a.id}>
                            Taste {slot}: {a.name}
                          </option>
                        ))}
                      </select>
                      {/* Wer von der anderen Seite der Anlage draufschaut,
                          dreht sich den Ausschnitt zurecht. */}
                      <button
                        type="button"
                        disabled={!areaId}
                        title="Ansicht dieser Taste um 90 Grad drehen"
                        className="btn w-14 px-2 py-1.5 text-xs disabled:opacity-35"
                        onClick={async () => {
                          await api.putControllerArea(id, slot, areaId, (rotation + 1) & 3);
                          reload();
                        }}
                      >
                        ⟳ {rotation * 90}°
                      </button>
                    </span>
                  );
                })}
              </span>
            </div>
          );
        })}
      </div>
      <p className="hint">
        Bleibt ein Feld leer, heißt die Steuerung nach ihrer Nummer. Die drei Auswahlfelder
        bestimmen, welchen Bereich des Gleisplans die jeweilige Weichentaste im Fahrpult öffnet —
        die Bereiche entstehen im Gleisplan-Editor.
      </p>
    </section>
  );
}
