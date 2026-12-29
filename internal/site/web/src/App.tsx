import { Button } from "@risinghq/ui/solid/button";
import { Spinner } from "@risinghq/ui/solid/elements";
import { Toaster, toast } from "@risinghq/ui/solid/overlay";
import {
  Errored,
  Loading,
  Match,
  Show,
  Switch,
  action,
  createEffect,
  createMemo,
  createOptimistic,
  onSettled,
  refresh,
} from "solid-js";

import { SignedOut, getBot, signOut, turn } from "./api.ts";
import { brand } from "./brand.ts";
import { FeatureList } from "./FeatureList.tsx";
import { FeaturePage } from "./FeaturePage.tsx";
import { Frame } from "./Frame.tsx";
import { Move } from "./Move.tsx";
import { Overview } from "./Overview.tsx";
import {
  CHATS,
  FEATURES,
  HOME,
  MOVE,
  PROMOTED,
  SETTINGS,
  feature,
  followLinks,
  linkTo,
  path,
  place,
  settingGroup,
} from "./route.ts";
import { Settings } from "./Settings.tsx";
import { SignIn } from "./SignIn.tsx";
import { reason, titled } from "./words.ts";
import "./App.css";

export function App() {
  onSettled(followLinks);
  onSettled(() => {
    if (brand) showIcon(brand.name);
  });

  return (
    <>
      <Errored
        fallback={(error, reset) => (
          <Failed
            error={error()}
            retry={() => {
              reset();
              focusScreen();
            }}
          />
        )}
      >
        <Loading fallback={<Waiting />}>
          <Site />
        </Loading>
      </Errored>
      <Toaster />
    </>
  );
}

function Waiting() {
  return (
    <main class="alone">
      <Spinner label="Asking the bot" />
    </main>
  );
}

function Failed(props: { error: unknown; retry: () => void }) {
  return (
    <Show
      when={!(props.error instanceof SignedOut)}
      fallback={<SignIn onDone={props.retry} />}
    >
      <main class="alone">
        <p role="alert">{reason(props.error)}</p>
        <Button onClick={props.retry}>Try again</Button>
      </main>
    </Show>
  );
}

/** How long a screen may take to show, which is what the bot gives a request. */
const PATIENCE = 30_000;

/**
 * Moves the focus off what a new screen replaced, so that Tab starts there. It
 * waits for the screen, and leaves the focus where a person has put it since.
 */
function focusScreen(until = performance.now() + PATIENCE) {
  requestAnimationFrame(() => {
    const screen = document.getElementById("main");

    if (!screen && performance.now() < until) {
      focusScreen(until);
    } else if (document.activeElement === document.body) {
      screen?.focus();
    }
  });
}

/**
 * Gives the tab the mark of the bot, or its initial, which tells the tabs of two
 * bots apart.
 */
function showIcon(name: string) {
  const icon = document.querySelector<HTMLLinkElement>("link[rel=icon]");
  const initial = encodeURIComponent(name.charAt(0).toUpperCase());

  if (icon) {
    icon.href =
      brand?.mark ??
      `data:image/svg+xml,<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 32 32'><rect width='32' height='32' rx='8' fill='seagreen'/><text x='16' y='23' font-family='sans-serif' font-size='20' font-weight='600' text-anchor='middle' fill='white'>${initial}</text></svg>`;
  }
}

const SCREENS: Record<string, string> = {
  [FEATURES]: "Features",
  [MOVE]: "Move data",
  [SETTINGS]: "Settings",
};

function Site() {
  const bot = createMemo(() => getBot());
  const [turned, setTurned] = createOptimistic<Record<string, boolean>>({});

  const features = createMemo(() =>
    bot().features.map((one) => ({ ...one, on: turned()[one.name] ?? one.on })),
  );
  const open = createMemo(() =>
    features().find((one) => one.name === feature()),
  );

  /** The addresses of the features with their own place in the navigation. */
  const promoted = createMemo(() =>
    features()
      .filter((one) => one.page)
      .map((one) => linkTo(one.name))
      .filter((address) => PROMOTED.includes(address)),
  );
  const hasChats = () => promoted().includes(CHATS);

  const change = action(function* (name: string, on: boolean) {
    setTurned((before) => ({ ...before, [name]: on }));

    try {
      yield turn(name, on);
    } catch (error) {
      toast.error(reason(error));
    }

    refresh(bot);
  });

  const leave = async () => {
    await signOut().catch(() => {});
    location.assign(HOME);
  };

  createEffect(
    () => ({
      name: bot().name,
      screen: SCREENS[path()] ?? (settingGroup() || titled(feature())),
    }),
    ({ name, screen }, before) => {
      document.title = screen ? `${screen} · ${titled(name)}` : titled(name);
      showIcon(name);
      if (before) focusScreen();
    },
  );

  return (
    <Frame
      bot={bot().name}
      promoted={promoted()}
      moves={bot().moves}
      onLeave={leave}
    >
      <Switch fallback={<Overview bot={bot().name} hasChats={hasChats()} />}>
        <Match when={path() === MOVE}>
          <Move />
        </Match>
        <Match when={place() === SETTINGS}>
          <Settings />
        </Match>
        <Match when={path() === FEATURES}>
          <FeatureList
            features={features().filter(
              (one) => !promoted().includes(linkTo(one.name)),
            )}
            groups={bot().groups ?? []}
            onTurn={change}
          />
        </Match>
        <Match when={open()} keyed={false}>
          {(one) => <FeaturePage feature={one()} onTurn={change} />}
        </Match>
      </Switch>
    </Frame>
  );
}
