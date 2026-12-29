// What the bot answers under /site/. The types mirror internal/site.

export type Feature = {
  name: string;
  about: string;
  /** The feature that this one is a part of. */
  of?: string;
  /** Always on, without a switch. */
  fixed?: boolean;
  /** What it cannot run without, and does not have. */
  needs?: string;
  on: boolean;
  page: boolean;
};

export const hasSwitch = (one: Feature) => !one.fixed && !one.needs;

export type Bot = {
  name: string;
  features: Feature[];
  /** The headings of the features, by their names. */
  groups?: { title: string; features: string[] }[];
  /** It keeps things that can go to another chat. */
  moves?: boolean;
};

export type Account = {
  service: string;
  name?: string;
  handle?: string;
  connected: boolean;
  /** What the operator has to do. Without it, the bot connects by itself. */
  remedy?: string;
  /** The bot has no account there, and can link one from here. */
  linkable?: boolean;
};

/** An attempt to link the bot to an account. */
export type Linking = {
  phase: "idle" | "asking" | "waiting" | "accepted" | "linked" | "failed";
  service?: string;
  /** The code to scan, as the address of an image. */
  picture?: string;
  /** The code to type. */
  code?: string;
  /** What went wrong. */
  why?: string;
};

export type Glance = { feature: string; figures: Figure[]; page: boolean };

export type Overview = {
  accounts: Account[];
  glances: Glance[];
  /** The settings without which the bot does not connect, and their groups. */
  missing: { title: string; group: string }[];
  activity: Activity;
};

/** What the bot answered in the last two weeks. */
export type Activity = { hours: ActiveHour[]; chats: ActiveChat[] };

export type ActiveHour = { at: string; answers: number };

export type ActiveChat = { name: string; answers: number; last: string };

export type Setting = {
  key: string;
  title: string;
  about: string;
  kind: "text" | "number" | "switch" | "time";
  choices?: string[];
  /** Where the value comes from. One from outside cannot change here. */
  source: "outside" | "saved" | "default";
  /** Empty for a secret. */
  value: string;
  default: string;
  secret?: boolean;
  /** The end of a secret that is set. */
  hint?: string;
  required?: boolean;
  missing?: boolean;
  /** Why the saved value is not in use. */
  problem?: string;
};

export type SettingGroup = { title: string; settings: Setting[] };

export type Figure = {
  label: string;
  value: string;
  of?: string;
  used?: number;
};

export type Days = {
  unit: string;
  decimals: number;
  bars: { day: string; amount: number }[];
};

export type Cell = string | number | { at: string };

export type Row = {
  id: string;
  cells: Cell[];
  values?: Record<string, FieldValue>;
  /** The labels of the row actions that do not apply to it. */
  hidden?: string[];
};

export type FieldValue = string | number | boolean | null;

export type Field = {
  name: string;
  label: string;
  hint?: string;
  kind:
    | "text"
    | "longtext"
    | "number"
    | "switch"
    | "choice"
    | "chat"
    | "secret";
  choices?: string[];
  optional?: boolean;
};

/** A question to the bot and what came of it. */
export type Talk = {
  id: string;
  title: string;
  at: { at: string };
  /** Why the operator should look at it. */
  marks?: string[];
  asked: string;
  /** What the bot did before it answered. */
  steps?: string[];
  answered: string;
  detail?: string;
  /** The label of the row action that the operator took on it. */
  chosen?: string;
  /** The labels of the row actions that would do nothing for it. */
  hidden?: string[];
};

export type Action = { label: string; confirm?: string; fields: Field[] };

export type Section = {
  title: string;
  about?: string;
  figures?: Figure[];
  days?: Days;
  columns?: string[];
  rows: Row[];
  talks?: Talk[];
  empty?: string;
  pictures?: boolean;
  /** What the forms of the actions start with. */
  values?: Record<string, FieldValue>;
  actions?: Action[];
  rowActions?: Action[];
};

export type Chat = { address: string; name: string };

export type Page = {
  sections: Section[];
  chats?: Chat[];
  /** How many hours back the page can look. Absent when it shows only now. */
  periods?: number[];
  /** How many hours back it looks. */
  period?: number;
};

export type Cargo = { chats: Chat[]; stays: { title: string; why: string }[] };

export type Load = {
  id: string;
  label: string;
  detail?: string;
  at?: { at: string };
};

export type Kind = { title: string; onlyMoves?: boolean; loads: Load[] };

type Chosen = { kind: string; id: string };

/** The password is missing or no longer the bot's. */
export class SignedOut extends Error {}

async function ask<T>(method: string, path: string, body?: unknown) {
  const response = await fetch(`/site/${path}`, {
    method,
    headers: { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  }).catch(() => {
    throw new Error("The bot does not answer. It may be restarting.");
  });
  const answer = await response.json().catch(() => ({}));

  if (response.status === 401) throw new SignedOut(answer.error);
  if (!response.ok) {
    throw new Error(answer.error ?? "The bot could not do that.");
  }

  return answer as T;
}

const part = encodeURIComponent;

export const getBot = () => ask<Bot>("GET", "bot");

export const getOverview = () => ask<Overview>("GET", "overview");

export const getSettings = () => ask<SettingGroup[]>("GET", "settings");

/** An empty value goes back to the default. The bot starts again. */
export const saveSettings = (values: Record<string, string>) =>
  ask("PUT", "settings", values);

export const getLinking = () => ask<Linking>("GET", "link");

/** Without a phone, the code is one to scan. */
export const startLinking = (account: { service: string; phone: string }) =>
  ask<Linking>("POST", "link", account);

export const stopLinking = () => ask<Linking>("DELETE", "link");

export const connectAgain = () => ask("POST", "connect");

/** Without hours, a page that looks back chooses them. */
export const getPage = (feature: string, hours?: number) =>
  ask<Page>(
    "GET",
    `pages/${part(feature)}${hours === undefined ? "" : `?hours=${hours}`}`,
  );

export const signIn = (proof: { password: string } | { link: string }) =>
  ask("POST", "session", proof);

export const signOut = () => ask("DELETE", "session");

export const turn = (feature: string, on: boolean) =>
  ask<Bot>("PUT", `features/${part(feature)}`, { on });

export const act = (
  target: { feature: string; section: string; action: string; row?: string },
  input: Record<string, FieldValue>,
) =>
  ask<{ said: string }>(
    "POST",
    `pages/${part(target.feature)}/${part(target.section)}/${part(target.action)}`,
    { row: target.row, input },
  );

export const getCargo = () => ask<Cargo>("GET", "cargo");

export const getCargoOf = (chat: string) =>
  ask<{ kinds: Kind[] }>("GET", `cargo/${part(chat)}`);

export const carry = (
  from: string,
  trip: { to: string; copy: boolean; loads: Chosen[] },
) =>
  ask<{ done: number; left: (Chosen & { why: string })[] }>(
    "POST",
    `cargo/${part(from)}`,
    trip,
  );

export const pictureOf = (feature: string, section: string, row: string) =>
  `/site/pictures/${part(feature)}/${part(section)}?row=${part(row)}`;
