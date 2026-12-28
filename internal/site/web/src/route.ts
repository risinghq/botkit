import { createSignal } from "solid-js";

/** The first screen of the dashboard. */
export const HOME = "/dashboard";

/** Where things go from one chat to another. */
export const MOVE = `${HOME}/move`;

export const SETTINGS = `${HOME}/settings`;

const FEATURES = `${HOME}/features/`;

const [path, setPath] = createSignal(location.pathname);

let link = location.hash.startsWith("#link.") ? location.hash.slice(1) : "";

// It signs in, so it stays neither in the address bar nor in the history.
if (link) history.replaceState(null, "", location.pathname);

/** The link that opened the page and signs in, or "". It works once. */
export function takeLink() {
  const taken = link;
  link = "";

  return taken;
}

/** The path of the open screen. */
export { path };

/** The feature whose page is open, or "" on another screen. */
export const feature = () =>
  path().startsWith(FEATURES)
    ? decodeURIComponent(path().slice(FEATURES.length))
    : "";

export const linkTo = (name: string) => FEATURES + encodeURIComponent(name);

/** Follows links between the pages without loading the app again. */
export function followLinks() {
  const onClick = (event: MouseEvent) => {
    const link = (event.target as Element).closest?.("a");
    const isPlain =
      event.button === 0 &&
      !(event.metaKey || event.ctrlKey || event.shiftKey || event.altKey);

    if (!link || !isPlain || event.defaultPrevented) return;
    if (link.origin !== location.origin || link.hash) return;

    event.preventDefault();
    history.pushState(null, "", link.href);
    setPath(location.pathname);
    scrollTo(0, 0);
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
