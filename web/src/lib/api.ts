import type { Area, ControllerArea, TrackPlan } from "./track";
import type { Connection, PortInfo } from "./types";

async function json<T>(res: Response): Promise<T> {
  if (!res.ok) {
    const body = (await res.json().catch(() => null)) as { error?: string } | null;
    throw new Error(body?.error ?? `${res.status} ${res.statusText}`);
  }
  return (await res.json()) as T;
}

export const api = {
  ports: () => fetch("/api/ports").then(json<PortInfo[]>),

  trackPlans: () => fetch("/api/trackplans").then(json<TrackPlan[]>),
  trackPlan: (id: number) => fetch(`/api/trackplans/${id}`).then(json<TrackPlan>),
  createTrackPlan: (name: string, cols: number, rows: number) =>
    fetch("/api/trackplans", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ name, cols, rows }),
    }).then(json<TrackPlan>),
  saveTrackPlan: (plan: TrackPlan) =>
    fetch(`/api/trackplans/${plan.id}`, {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(plan),
    }).then(json<{ ok: boolean }>),
  deleteTrackPlan: (id: number) =>
    fetch(`/api/trackplans/${id}`, { method: "DELETE" }).then(json<{ ok: boolean }>),

  putArea: (area: Partial<Area>) =>
    fetch("/api/areas", {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(area),
    }).then(json<Area>),
  deleteArea: (id: number) =>
    fetch(`/api/areas/${id}`, { method: "DELETE" }).then(json<{ ok: boolean }>),

  putControllerArea: (controller: number, slot: number, areaId: number, rotation = 0) =>
    fetch(`/api/controllers/${controller}/areas/${slot}`, {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ areaId, rotation }),
    }).then(json<ControllerArea>),
  connection: () => fetch("/api/connection").then(json<Connection>),
  saveConnection: (c: Connection) =>
    fetch("/api/connection", {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(c),
    }).then(json<Connection>),
};
