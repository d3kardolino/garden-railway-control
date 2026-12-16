import { useEffect, useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import LocoStrip from "../components/LocoStrip";
import TurnoutIcon from "../components/TurnoutIcon";
import LocoPicker from "../components/LocoPicker";
import SpeedBar from "../components/SpeedBar";
import { busClient, useAppState } from "../lib/bus";
import {
  controllerName,
  locoImage,
  locoName,
  matchStoredConsist,
  useRoster,
} from "../lib/roster";
import type { Member } from "../lib/types";

/** The cab, laid out like the LGB universal handheld 55015 and the mockup:
 *  black STOP at the top, the take-over LED centred above the display, the
 *  round function keys under it, and the direction controls at the very
 *  bottom where a thumb reaches them. Everything fits one screen — nothing
 *  here is worth scrolling for while a train is moving. */
export default function Cab() {
  const params = useParams();
  const navigate = useNavigate();
  const controller = Number(params.id ?? 1);
  const { caps, locos, selections, power, lastError, exclusive } = useAppState();
  const { roster } = useRoster();
  const [picking, setPicking] = useState<null | "replace" | "add">(null);

  useEffect(() => {
    busClient.setController(controller);
  }, [controller]);

  const members: Member[] = selections[controller] ?? [];
  const lead = members[0];
  const leadState = lead ? locos[lead.addr] : undefined;
  const steps = caps?.speedSteps ?? 14;

  // The train's direction of travel: the lead engine's, unless it is coupled
  // the other way round.
  const forward = leadState
    ? leadState.forward !== (lead?.invert ?? false)
    : true;
  const step = leadState?.step ?? 0;
  const signed = forward ? step : -step;

  const stored = matchStoredConsist(
    roster.consists,
    members.map((m) => m.addr),
  );

  // Engines of this train a universal handheld has taken over. The central
  // ignores every command of ours for them until the handheld lets go, so
  // the regulator is locked meanwhile instead of pretending to work.
  const takenByHandheld = members.filter(
    (m) => locos[m.addr]?.owner.kind === "handheld",
  );
  const blocked = takenByHandheld.length > 0;

  // The handheld's red lamp above the display: lit while this controller may
  // drive the loco, dark while somebody else holds it.
  const ledOn =
    !lead ||
    !leadState ||
    leadState.owner.kind === "none" ||
    (leadState.owner.kind === "controller" &&
      leadState.owner.controller === controller);

  const drive = (next: number) => {
    const clamped = Math.max(-steps, Math.min(steps, next));
    busClient.send({
      type: "drive",
      step: Math.abs(clamped),
      // At a standstill the direction stays as it is, so that the round key
      // can flip it without the loco moving.
      forward: clamped === 0 ? forward : clamped > 0,
    });
  };

  // The round key between the arrows stops the loco; pressed again while
  // already stopped it reverses the direction without moving it.
  const roundKey = () => {
    if (step > 0) {
      drive(0);
      return;
    }
    busClient.send({ type: "drive", step: 0, forward: !forward });
  };

  // Coupling: an engine joins only in the train's own state. A running
  // train takes engines at its own step and direction (a handheld double
  // header let go, say), a standing one only standing engines, which then
  // face its way. The server checks the same; here the rest is greyed out.
  const couplingBlock = (addr: number): string | null => {
    if (exclusive) return "nur im Co-Pilot-Modus";
    const lo = locos[addr];
    const s = lo?.step ?? 0;
    const dir = (f: boolean) => (f ? "vorwärts" : "rückwärts");
    if (step > 0) {
      if (s === 0) return "steht, der Zug fährt";
      if (s !== step || lo.forward !== forward) return `fährt Stufe ${s} ${dir(lo.forward)}`;
      return null;
    }
    return s > 0 ? `fährt Stufe ${s}, der Zug steht` : null;
  };

  const pick = (addr: number) => {
    const next: Member[] =
      picking === "add"
        ? [...members, { addr, invert: false }]
        : [{ addr, invert: false }];
    busClient.send({ type: "select", members: next });
    setPicking(null);
  };

  const stopped = power?.known && !power.on;

  return (
    // On a phone the cab fills the screen; on anything wider it keeps the
    // proportions of the handheld and sits in its red housing, the way the
    // mockup draws it.
    <div className="flex h-[100dvh] justify-center overflow-hidden bg-case sm:p-4">
      <div className="pult-frame flex w-full max-w-[420px] flex-col bg-case sm:px-2 sm:py-1">
        {/* Top bar: the way out on the left where the menu used to be, the
            black STOP centred. Everything else is reached from the start
            screen, so the cab needs no menu of its own. */}
        <header className="relative flex items-center px-3 pt-[max(1rem,env(safe-area-inset-top))] pb-2">
          <button
            type="button"
            aria-label="Zurück zur Steuerungsauswahl"
            title="Zurück zur Steuerungsauswahl"
            onClick={() => navigate("/")}
            className="absolute left-3 top-1/2 flex h-11 w-11 -translate-y-1/2 items-center justify-center text-3xl leading-none text-black/70"
          >
            ×
          </button>
          <button
            type="button"
            onClick={() => busClient.send({ type: "power", on: !!stopped })}
            className={`stopkey mx-14 h-12 flex-1 text-lg ${stopped ? "stopkey-tripped" : ""}`}
            title={
              stopped
                ? "Die Anlage ist stromlos — drücken, um den Fahrbetrieb wieder einzuschalten"
                : "Nothalt: unterbricht die Stromversorgung der ganzen Anlage"
            }
          >
            STOP
          </button>
        </header>

      <main className="flex min-h-0 flex-1 flex-col gap-2 px-3 pb-[max(0.5rem,env(safe-area-inset-bottom))]">
          {/* Take-over lamp, centred above the display as on the handheld. */}
          <div className="flex items-center justify-center gap-2">
            <span
              className={`inline-block h-3.5 w-3.5 rounded-full border border-black/25 ${
                ledOn ? "bg-lgb-red" : "bg-black/20"
              }`}
              style={ledOn ? { boxShadow: "0 0 8px #e2001a" } : undefined}
            />
            <span className="truncate text-[11px] text-black/55">
              {controllerName(roster, controller)} ·{" "}
              {blocked
                ? "Handy fährt mit"
                : ledOn
                  ? "Lok steuerbar"
                  : "Lok wird anderswo gefahren"}
            </span>
          </div>

          {/* Display — tapping it picks a loco. */}
          <section className="display relative flex items-center gap-3 px-3 py-2">
            <button
              type="button"
              onClick={() => setPicking("replace")}
              className="flex min-w-0 flex-1 items-center gap-3 text-left"
            >
              {members.length > 1 ? (
                // Doppeltraktion: die Bilder aneinandergehängt wie die Loks
                // am Zug, darunter die Adressen. Der Name entfällt — ob er
                // neben zwei Bildern noch Platz hätte, hinge von seiner
                // Länge ab.
                <span className="flex min-w-0 flex-1 flex-col gap-1">
                  <span className="flex min-w-0">
                    <LocoStrip images={members.map((m) => locoImage(roster, m.addr))} />
                  </span>
                  <span className="block truncate text-[11px] text-black/60">
                    Adresse {members.map((m) => m.addr).join(" + ")}
                    {stored && ` · „${stored.name}" der Zentrale`}
                  </span>
                </span>
              ) : (
                <>
                  <LocoStrip images={[lead ? locoImage(roster, lead.addr) : undefined]} />
                  <span className="min-w-[5.5rem] flex-1">
                    <span className="block truncate text-lg font-bold leading-tight">
                      {lead ? locoName(roster, lead.addr) : "Lok wählen"}
                    </span>
                    <span className="block truncate text-[11px] text-black/60">
                      {lead ? `Adresse ${lead.addr}` : "auf das Display tippen"}
                    </span>
                  </span>
                </>
              )}
              {/* Only the speed step. The direction is already unmistakable
                  on the regulator above the arrow keys, and saying it twice
                  costs the loco name its room. */}
              <span className="shrink-0 text-3xl font-black leading-none">{step}</span>
            </button>

            <span className="flex flex-col gap-1.5">
              {lead && (
                <button
                  type="button"
                  aria-label="Lok abwählen"
                  title="Lok abwählen und freigeben"
                  onClick={() =>
                    busClient.send({ type: "select", members: [] })
                  }
                  className="key h-11 w-11 text-xl leading-none"
                >
                  ×
                </button>
              )}
              {lead && (
                <button
                  type="button"
                  aria-label="Doppeltraktion"
                  title={
                    exclusive
                      ? "Doppeltraktion nur im Co-Pilot-Modus"
                      : step > 0
                        ? `Lok hinzufügen, die wie der Zug mit Stufe ${step} fährt`
                        : "Stehende Lok hinzufügen"
                  }
                  onClick={() => setPicking("add")}
                  className={`h-11 w-11 rounded-full bg-lgb-red text-xl font-bold leading-none text-white ${
                    exclusive ? "opacity-40" : ""
                  }`}
                >
                  +
                </button>
              )}
            </span>
          </section>

          {members.length > 1 && (
            <div className="flex flex-wrap gap-1.5 text-[11px]">
              {members.slice(1).map((m) => (
                <span
                  key={m.addr}
                  className="flex items-center gap-1 rounded bg-black/5 px-2 py-1"
                >
                  {locoName(roster, m.addr)}
                  <button
                    type="button"
                    onClick={() =>
                      busClient.send({
                        type: "select",
                        members: members.map((x) =>
                          x.addr === m.addr ? { ...x, invert: !x.invert } : x,
                        ),
                      })
                    }
                    className={`rounded px-1 ${m.invert ? "bg-lgb-red text-white" : "bg-black/10"}`}
                    title="Lok steht andersherum auf dem Gleis"
                  >
                    ⇄
                  </button>
                  <button
                    type="button"
                    onClick={() =>
                      busClient.send({
                        type: "select",
                        members: members.filter((x) => x.addr !== m.addr),
                      })
                    }
                    title="aus der Traktion nehmen und freigeben"
                  >
                    ×
                  </button>
                </span>
              ))}
            </div>
          )}

          {/* Function keys on their silver inlay, four to a row as on the
            handheld: 1 to 8 are loco functions, 9 is the light. Verified
            against the 55015 manual. */}
          <section className="grid grid-cols-4 gap-2.5 px-0.5">
            {[1, 2, 3, 4, 5, 6, 7, 8].map((n) => (
              <button
                key={n}
                type="button"
                disabled={!lead}
                onClick={() => busClient.send({ type: "fn", fn: n })}
                className={`fkey aspect-square w-full text-lg disabled:opacity-35 ${
                  leadState?.functions?.[n - 1] ? "fkey-on" : ""
                }`}
              >
                {n}
              </button>
            ))}
            <button
              type="button"
              disabled={!lead}
              onClick={() => busClient.send({ type: "fn", fn: 0 })}
              title="Taste 9: Lokbeleuchtung"
              className={`fkey aspect-square w-full disabled:opacity-35 ${
                leadState?.light ? "fkey-on" : ""
              }`}
            >
              <svg viewBox="0 0 24 24" className="h-6 w-6" aria-label="Licht">
                <circle cx="12" cy="12" r="4.5" fill="currentColor" />
                {[0, 45, 90, 135, 180, 225, 270, 315].map((a) => (
                  <rect
                    key={a}
                    x="11.2"
                    y="1.5"
                    width="1.6"
                    height="3.6"
                    rx="0.8"
                    fill="currentColor"
                    transform={`rotate(${a} 12 12)`}
                  />
                ))}
              </svg>
            </button>
            {/* Three ways into the interlocking, one per area of the track
              diagram this controller watches over. The areas themselves are
              drawn in stage 3; the keys sit here already so the keypad does
              not rearrange itself once they work. */}
            {[1, 2, 3].map((area) => (
              <button
                key={area}
                type="button"
                onClick={() => navigate(`/c/${controller}/stellwerk/${area}`)}
                title={`Zum Stellwerk, Bereich ${area}`}
                className="fkey aspect-square w-full flex-col gap-0.5"
              >
                <TurnoutIcon className="w-8" />
                <span className="text-[0.65rem] font-semibold leading-none opacity-75">
                  {area}
                </span>
              </button>
            ))}
          </section>

          {blocked && (
            <p
              role="status"
              className="rounded border-2 border-lgb-red bg-white px-2 py-1.5 text-sm font-semibold text-lgb-red"
            >
              Handy hat{" "}
              {takenByHandheld.map((m) => `Lok ${m.addr}`).join(" und ")}{" "}
              übernommen – Steuerung erst nach Freigabe
            </p>
          )}

          {lastError && (
            <p className="rounded border border-lgb-red bg-white px-2 py-1 text-[11px] text-lgb-red">
              {lastError.message}
              <button
                type="button"
                className="ml-2 underline"
                onClick={() => busClient.clearError()}
              >
                ok
              </button>
            </p>
          )}

          <div className="flex-1" />

          {/* The regulator and the direction keys sit at the bottom, within
            thumb's reach. */}
          <SpeedBar
            signed={signed}
            steps={steps}
            disabled={!lead || blocked}
            onPick={drive}
          />

          <div className="flex items-center justify-between gap-2 pb-1">
            <button
              type="button"
              disabled={!lead || blocked}
              aria-label="rückwärts / langsamer"
              onClick={() => drive(signed - 1)}
              className="redkey flex h-24 flex-1 items-center justify-center"
            >
              <svg
                viewBox="0 0 100 100"
                className="h-20 w-20"
                fill="currentColor"
              >
                <path d="M78 8 14 50l64 42z" className="keyring" />
              </svg>
            </button>
            <button
              type="button"
              disabled={!lead || blocked}
              aria-label={step > 0 ? "Halt" : "Fahrtrichtung wechseln"}
              title={
                step > 0
                  ? "Halt mit Auslauf"
                  : "Fahrtrichtung wechseln, ohne anzufahren"
              }
              onClick={roundKey}
              className="redkey flex h-24 w-24 shrink-0 items-center justify-center"
            >
              <svg
                viewBox="0 0 100 100"
                className="h-[4.5rem] w-[4.5rem]"
                fill="currentColor"
              >
                <circle cx="50" cy="50" r="42" className="keyring" />
              </svg>
            </button>
            <button
              type="button"
              disabled={!lead || blocked}
              aria-label="vorwärts / schneller"
              onClick={() => drive(signed + 1)}
              className="redkey flex h-24 flex-1 items-center justify-center"
            >
              <svg
                viewBox="0 0 100 100"
                className="h-20 w-20"
                fill="currentColor"
              >
                <path d="M22 8l64 42-64 42z" className="keyring" />
              </svg>
            </button>
          </div>
        </main>
      </div>

      {picking && (
        <LocoPicker
          roster={roster}
          locos={locos}
          controller={controller}
          selected={members.map((m) => m.addr)}
          title={picking === "add" ? "Lok hinzufügen" : "Lok wählen"}
          notice={
            picking !== "add"
              ? undefined
              : exclusive
                ? "Doppeltraktion nur im Co-Pilot-Modus: Die Zentrale lässt das Interface nur eine Lok sperren. Umstellen unter Einrichtung · Interface."
                : step > 0
                  ? `Der Zug fährt mit Stufe ${step} ${forward ? "vorwärts" : "rückwärts"}. Hinzufügen lässt sich nur eine Lok, die genauso fährt.`
                  : undefined
          }
          unavailable={picking === "add" ? couplingBlock : undefined}
          onPick={pick}
          onClose={() => setPicking(null)}
        />
      )}
    </div>
  );
}
