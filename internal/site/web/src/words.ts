import type { ActiveHour, Cell, Days } from "./api.ts";

const PROPER: Record<string, string> = {
  github: "GitHub",
  youtube: "YouTube",
  latex: "LaTeX",
};

/** A feature's name as a title. */
export const titled = (name: string) =>
  PROPER[name] ?? name.charAt(0).toUpperCase() + name.slice(1);

const moment = new Intl.DateTimeFormat("en", {
  day: "numeric",
  month: "short",
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
});

const date = new Intl.DateTimeFormat("en", {
  day: "numeric",
  month: "short",
  year: "numeric",
});

const YEAR = 365 * 24 * 60 * 60 * 1000;

/** A cell as text, with a time in the reader's timezone. */
export function shown(cell: Cell): string {
  if (typeof cell === "number") return cell.toLocaleString("en");
  if (typeof cell === "string") return cell;

  const at = new Date(cell.at);
  const isNear = Math.abs(at.getTime() - Date.now()) < YEAR / 2;
  return (isNear ? moment : date).format(at);
}

/** A number of hours in the shortest words, such as "3 days". */
export function hoursLong(hours: number): string {
  const isDays = hours > 24;

  return new Intl.NumberFormat("en", {
    style: "unit",
    unit: isDays ? "day" : "hour",
    unitDisplay: "long",
  }).format(isDays ? hours / 24 : hours);
}

/** A cell as something that sorts. */
export const sortable = (cell: Cell) =>
  typeof cell === "object" ? cell.at : cell;

/** A day such as 2026-12-24, which is no moment in any timezone. */
export const dayName = (day: string) =>
  new Date(`${day}T00:00:00Z`).toLocaleDateString("en", {
    day: "numeric",
    month: "short",
    timeZone: "UTC",
  });

const relative = new Intl.RelativeTimeFormat("en", { numeric: "auto" });

const MINUTE = 60 * 1000;
const HOUR = 60 * MINUTE;
const DAY = 24 * HOUR;

/** How long ago a moment was, such as "3 hours ago". */
export function ago(at: string): string {
  const past = Date.now() - new Date(at).getTime();

  if (past < MINUTE) return "just now";
  if (past < HOUR) return relative.format(-Math.floor(past / MINUTE), "minute");
  if (past < DAY) return relative.format(-Math.floor(past / HOUR), "hour");

  return relative.format(-Math.floor(past / DAY), "day");
}

const localDay = (at: Date) =>
  [at.getFullYear(), at.getMonth() + 1, at.getDate()]
    .map((part) => String(part).padStart(2, "0"))
    .join("-");

/** The answers of the last days, today included, in the reader's timezone. */
export function lastDays(hours: ActiveHour[], count: number): Days["bars"] {
  const amounts = new Map<string, number>();

  for (const { at, answers } of hours) {
    const day = localDay(new Date(at));
    amounts.set(day, (amounts.get(day) ?? 0) + answers);
  }

  const now = new Date();

  return Array.from({ length: count }, (_, index) => {
    const at = new Date(
      now.getFullYear(),
      now.getMonth(),
      now.getDate() - (count - 1 - index),
    );
    const day = localDay(at);

    return { day, amount: amounts.get(day) ?? 0 };
  });
}

const list = new Intl.ListFormat("en");

export const listed = (names: string[]) => list.format(names);

export const reason = (error: unknown) =>
  error instanceof Error ? error.message : "The bot could not do that.";
