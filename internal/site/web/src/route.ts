import { createSignal } from "solid-js";

/** The first screen of the dashboard. */
export const HOME = "/dashboard";

/** Where things go from one chat to another. */
export const MOVE = `${HOME}/move`;

export const SETTINGS = `${HOME}/settings`;

export const FEATURES = `${HOME}/features`;

/** Where the operator chooses the chats of the bot, which is a feature too. */
export const CHATS = `${FEATURES}/chats`;

/** What people asked and what the bot answered. */
export const ANSWERS = `${FEATURES}/answers`;

/** What went wrong lately. */
export const REPORT = `${FEATURES}/report`;

/** The features with a place of their own in the navigation. */
export const PROMOTED = [CHATS, ANSWERS, REPORT];

const [path, setPath] = createSignal(location.pathname);

let link = "";

/** Keeps the link of the address, if it has one. */
function keepLink() {
  if (!location.hash.startsWith("#link.")) return;

  link = location.hash.slice(1);
  // It signs in, so it stays neither in the address bar nor in the history.
  history.replaceState(null, "", location.pathname);
}

keepLink();

// Someone can paste the link in the tab that already has the website open.
addEventListener("hashchange", keepLink);

/** The link that opened the page and signs in, or "". It works once. */
export function takeLink() {
  const taken = link;
  link = "";

  return taken;
}

/** The path of the open screen. */
export { path };

/** What the path names under a screen, or "" when it names nothing. */
const under = (screen: string) =>
  path().startsWith(`${screen}/`)
    ? decodeURIComponent(path().slice(screen.length + 1))
    : "";

/** The feature whose page is open, or "" on another screen. */
export const feature = () => under(FEATURES);

/** The subject whose settings are open, or "" on another screen. */
export const settingGroup = () => under(SETTINGS);

export const linkTo = (name: string) =>
  `${FEATURES}/${encodeURIComponent(name)}`;

export const linkToSettings = (group: string) =>
  `${SETTINGS}/${encodeURIComponent(group)}`;

/** The place in the navigation that the open screen belongs to. */
export const place = () =>
  [...PROMOTED, FEATURES, SETTINGS, MOVE].find(
    (one) => path() === one || path().startsWith(`${one}/`),
  ) ?? HOME;

/** Follows links between the pages without loading the app again. */
export function followLinks() {
  const onClick = (event: MouseEvent) => {
    const link = (event.target as Element).closest?.("a");
    const isPlain =
      event.button === 0 &&
      !(event.metaKey || event.ctrlKey || event.shiftKey || event.altKey);

    if (!link || !isPlain || event.defaultPrevented) return;
    if (link.origin !== location.origin || link.hash) return;
    if (!link.pathname.startsWith(HOME)) return;

    event.preventDefault();
    history.pushState(null, "", link.href);
    setPath(location.pathname);
    document.getElementById("main")?.scrollTo(0, 0);
  };
  const onBack = () => setPath(location.pathname);

  if (!location.pathname.startsWith(HOME)) history.replaceState(null, "", HOME);

  document.addEventListener("click", onClick);
  addEventListener("popstate", onBack);

  return () => {
    document.removeEventListener("click", onClick);
    removeEventListener("popstate", onBack);
  };
}
