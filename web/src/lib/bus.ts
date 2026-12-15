import { useSyncExternalStore } from "react";
import { refreshFavicon } from "./favicon";
import type {
  ActiveRoute,
  Caps,
  Command,
  Device,
  Loco,
  LogEntry,
  Member,
  Power,
  Selection,
  Status,
  Turnout,
} from "./types";

/** Everything the server tells us, in one place. Browsers keep no authority
 *  of their own: they render this and send intents back. */
export type AppState = {
  online: boolean;
  caps: Caps | null;
  status: Status | null;
  power: Power | null;
  device: Device | null;
  locos: Record<number, Loco>;
  turnouts: Record<number, Turnout>;
  routes: ActiveRoute[];
  log: LogEntry[];
  selections: Record<number, Member[]>;
  /** Locos locked against the handhelds. The central locks one per device,
   *  so a double header only exists while this is off (co-pilot). */
  exclusive: boolean;
  /** Bumped whenever the roster changed, so views can refetch it. */
  rosterVersion: number;
  lastError: { message: string; at: number } | null;
};

const MAX_LOG = 1000;

const initial: AppState = {
  online: false,
  caps: null,
  status: null,
  power: null,
  device: null,
  locos: {},
  turnouts: {},
  routes: [],
  log: [],
  exclusive: false,
  selections: {},
  rosterVersion: 0,
  lastError: null,
};

class BusClient {
  private state: AppState = initial;
  private listeners = new Set<() => void>();
  private socket: WebSocket | null = null;
  private retry = 0;
  private reopen = false;
  private controller = 0;
  private closed = false;

  getSnapshot = () => this.state;

  subscribe = (fn: () => void) => {
    this.listeners.add(fn);
    return () => this.listeners.delete(fn);
  };

  private set(patch: Partial<AppState>) {
    this.state = { ...this.state, ...patch };
    this.listeners.forEach((fn) => fn());
  }

  /** The controller number travels with the socket, so the server knows who
   *  is claiming a loco. 0 is an anonymous client such as the debug page. */
  setController(n: number) {
    if (n === this.controller) return;
    this.controller = n;
    // The controller number travels in the socket's URL, so switching means
    // reconnecting. Do it at once rather than through the back-off path,
    // which would show "offline" for a second every time a cab is opened.
    this.reopen = true;
    this.socket?.close();
  }

  connect() {
    if (this.socket || this.closed) return;
    const proto = location.protocol === "https:" ? "wss" : "ws";
    const ws = new WebSocket(`${proto}://${location.host}/ws?controller=${this.controller}`);
    this.socket = ws;

    ws.onopen = () => {
      this.retry = 0;
      this.set({ online: true });
    };
    ws.onclose = () => {
      this.socket = null;
      if (this.reopen) {
        this.reopen = false;
        this.connect();
        return;
      }
      this.set({ online: false });
      // Back off, but never give up: the server may just be restarting.
      const wait = Math.min(1000 * 2 ** this.retry++, 10000);
      setTimeout(() => this.connect(), wait);
    };
    ws.onerror = () => ws.close();
    ws.onmessage = (ev) => this.handle(JSON.parse(ev.data));
  }

  private handle(msg: Record<string, unknown>) {
    switch (msg.type) {
      case "snapshot": {
        const locos: Record<number, Loco> = {};
        for (const l of (msg.locos as Loco[]) ?? []) locos[l.addr] = l;
        const turnouts: Record<number, Turnout> = {};
        for (const t of (msg.turnouts as Turnout[]) ?? []) turnouts[t.addr] = t;
        this.set({
          caps: msg.caps as Caps,
          status: msg.status as Status,
          power: (msg.power as Power) ?? null,
          device: (msg.device as Device) ?? null,
          exclusive: !!(msg.connection as { exclusiveByDefault?: boolean } | undefined)
            ?.exclusiveByDefault,
          locos,
          turnouts,
          routes: (msg.routes as ActiveRoute[]) ?? [],
          log: ((msg.log as LogEntry[]) ?? []).slice(-MAX_LOG),
          selections: Object.fromEntries(
            ((msg.selections as Selection[]) ?? []).map((s) => [s.controller, s.members]),
          ),
        });
        break;
      }
      case "status":
        this.set({ status: msg.status as Status });
        break;
      case "power":
        this.set({ power: msg.power as Power });
        break;
      case "connection":
        this.set({
          exclusive: !!(msg.connection as { exclusiveByDefault?: boolean } | undefined)
            ?.exclusiveByDefault,
        });
        break;
      case "device":
        this.set({ device: msg.device as Device });
        break;
      case "logoChanged":
        refreshFavicon();
        break;
      case "loco": {
        const loco = msg.loco as Loco;
        this.set({ locos: { ...this.state.locos, [loco.addr]: loco } });
        break;
      }
      case "turnout": {
        const t = msg.turnout as Turnout;
        this.set({ turnouts: { ...this.state.turnouts, [t.addr]: t } });
        break;
      }
      case "routes": {
        this.set({ routes: (msg.routes as ActiveRoute[]) ?? [] });
        break;
      }
      case "bus": {
        const log = this.state.log.concat(msg.entry as LogEntry);
        this.set({ log: log.length > MAX_LOG ? log.slice(-MAX_LOG) : log });
        break;
      }
      case "selection": {
        const sel = msg.selection as Selection;
        this.set({ selections: { ...this.state.selections, [sel.controller]: sel.members } });
        break;
      }
      case "rosterChanged":
        this.set({ rosterVersion: this.state.rosterVersion + 1 });
        break;
      case "logCleared":
        this.set({ log: [] });
        break;
      case "error":
        this.set({ lastError: { message: String(msg.message), at: Date.now() } });
        break;
    }
  }

  send(cmd: Command) {
    if (this.socket?.readyState === WebSocket.OPEN) {
      this.socket.send(JSON.stringify(cmd));
      return;
    }
    // Fall back to REST so a command is not silently lost while the socket
    // is reconnecting.
    void fetch(`/api/command?controller=${this.controller}`, {
      method: "POST",
      body: JSON.stringify(cmd),
    });
  }

  clearError() {
    this.set({ lastError: null });
  }
}

export const busClient = new BusClient();
busClient.connect();

export function useAppState(): AppState {
  return useSyncExternalStore(busClient.subscribe, busClient.getSnapshot);
}
