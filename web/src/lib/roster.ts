import { useCallback, useEffect, useState } from "react";
import { useAppState } from "./bus";
import type { Consist, Roster, RosterImage, RosterLoco } from "./types";

const empty: Roster = {
  locos: [],
  consists: [],
  images: [],
  controllers: [],
  areas: [],
  controllerAreas: [],
};

/** The roster lives in SQLite rather than in the live state, so it is fetched
 *  over REST — and refetched whenever the server says it changed. */
export function useRoster() {
  const { rosterVersion } = useAppState();
  const [roster, setRoster] = useState<Roster>(empty);
  const [loaded, setLoaded] = useState(false);

  const reload = useCallback(() => {
    fetch("/api/roster")
      .then((r) => r.json())
      .then((d: Roster) => {
        setRoster(d);
        setLoaded(true);
      })
      .catch(() => setLoaded(true));
  }, []);

  useEffect(reload, [reload, rosterVersion]);
  return { roster, loaded, reload };
}

export function imageUrl(id?: string) {
  return id ? `/api/images/${id}/file` : undefined;
}

export function locoName(roster: Roster, addr: number) {
  return roster.locos.find((l) => l.addr === addr)?.name ?? `Lok ${addr}`;
}

export function locoImage(roster: Roster, addr: number): RosterImage | undefined {
  const id = roster.locos.find((l) => l.addr === addr)?.imageId;
  return roster.images.find((i) => i.id === id);
}

/** A combination the central knows, matched regardless of order: the operator
 *  may well add the engines the other way round. */
export function matchStoredConsist(consists: Consist[], addrs: number[]): Consist | undefined {
  if (addrs.length < 2) return undefined;
  const key = [...addrs].sort((a, b) => a - b).join(",");
  return consists.find(
    (c) =>
      c.members.length === addrs.length &&
      c.members
        .map((m) => m.addr)
        .sort((a, b) => a - b)
        .join(",") === key,
  );
}

/** What to call a cab: the operator's name if there is one, otherwise the
 *  plain number. */
export function controllerName(roster: Roster, id: number) {
  return roster.controllers?.find((c) => c.id === id)?.name ?? `Steuerung ${id}`;
}

export function sortedLocos(roster: Roster): RosterLoco[] {
  return [...roster.locos].sort((a, b) => a.addr - b.addr);
}
