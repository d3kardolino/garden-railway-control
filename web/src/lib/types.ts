export type Caps = {
  id: string;
  name: string;
  speedSteps: number;
  minLocoAddr: number;
  maxLocoAddr: number;
  minTurnoutAddr: number;
  maxTurnoutAddr: number;
  functionCount: number;
  functionsAreToggle: boolean;
  supportsExclusiveLock: boolean;
  reportsTurnoutFeedback: boolean;
};

export type Status = {
  connected: boolean;
  port: string;
  baud: number;
  simulated: boolean;
  error?: string;
  since: string;
  droppedBytes: number;
};

export type Owner = {
  kind: "none" | "controller" | "handheld";
  controller?: number;
  since: string;
};

export type Loco = {
  addr: number;
  step: number;
  forward: boolean;
  emergency: boolean;
  light: boolean;
  functions: boolean[];
  owner: Owner;
  lastSeen: string;
};

export type Power = {
  known: boolean;
  on: boolean;
  since: string;
  tripped: boolean;
};

export type Device = {
  known: boolean;
  set: boolean;
  id: number;
  /** Authenticity check of the interface: "" before any, then pending, ok or wrong. */
  auth: "" | "pending" | "ok" | "wrong";
  challenge: number;
  expected: number;
  answer: number;
};

export type Turnout = {
  addr: number;
  branch: boolean;
  known: boolean;
  updated: string;
};

export type LogEntry = {
  seq: number;
  time: string;
  dir: "tx" | "rx";
  hex: string;
  kind: string;
  text: string;
  fromHandheld: boolean;
  locoAddr?: number;
};

export type PortInfo = {
  name: string;
  label: string;
  isUsb: boolean;
  vid?: string;
  pid?: string;
  serialNumber?: string;
  product?: string;
};

export type Connection = {
  driver: string;
  simulated: boolean;
  port: { name: string; vid?: string; pid?: string; serialNumber?: string };
  baud: number;
  minGapMs: number;
  routeGapMs: number;
  stopRepeats: number;
  functionsTransparent: boolean;
  exclusiveByDefault: boolean;
  simHandyLocos: number[] | null;
};

export type RosterImage = {
  id: string;
  filename: string;
  contentType: string;
  source: "library" | "upload";
  label: string;
  width: number;
  height: number;
};

export type RosterLoco = {
  addr: number;
  name: string;
  imageId?: string;
};

export type Member = {
  addr: number;
  invert: boolean;
};

export type Consist = {
  id: number;
  name: string;
  slot?: number;
  members: Member[];
};

export type ControllerName = {
  id: number;
  name: string;
};

export type RosterArea = {
  id: number;
  planId: number;
  name: string;
  x: number;
  y: number;
  w: number;
  h: number;
};

export type RosterControllerArea = {
  controller: number;
  slot: number;
  areaId: number;
  rotation: number;
};

export type Roster = {
  locos: RosterLoco[];
  consists: Consist[];
  images: RosterImage[];
  controllers: ControllerName[];
  areas: RosterArea[];
  controllerAreas: RosterControllerArea[];
};

export type Selection = {
  controller: number;
  members: Member[];
  since: string;
};

export type Command =
  | { type: "claim" | "release" | "resetFn"; addr: number }
  // Without an address the emergency stop applies to whatever the
  // controller currently holds.
  | { type: "estop"; addr?: number }
  | { type: "speed"; addr: number; step: number; forward: boolean }
  | { type: "fn"; addr?: number; fn: number }
  | { type: "turnout"; addr: number; branch: boolean }
  | { type: "raw"; hex: string }
  | { type: "estopAll" }
  | { type: "power"; on: boolean }
  | { type: "deviceId"; id: number }
  | { type: "select"; members: Member[] }
  | { type: "drive"; step: number; forward: boolean }
  | {
      type: "route";
      planId: number;
      cells: { x: number; y: number }[];
      steps: { addr: number; branch: boolean }[];
      release: { addr: number; branch: boolean }[];
    }
  | { type: "routeClear"; routeId: number }
  | { type: "clearLog" };

/** Eine gestellte Fahrstraße, wie der Server sie allen Geräten meldet. */
export type ActiveRoute = {
  id: number;
  planId: number;
  cells: { x: number; y: number }[];
  release: { addr: number; branch: boolean }[];
  set: string;
};
