import { Button } from "@risinghq/ui/solid/button";
import { Spinner } from "@risinghq/ui/solid/elements";
import {
  Errored,
  For,
  Loading,
  Match,
  Show,
  Switch,
  createMemo,
  onSettled,
  refresh,
} from "solid-js";

import { getOverview, type Account, type Glance } from "./api.ts";
import { ConnectAgain, LinkAccount } from "./LinkAccount.tsx";
import { SETTINGS, linkTo } from "./route.ts";
import { reason } from "./words.ts";
import "./Overview.css";

/** Whether the bot is online, as whom, and what it has done and kept. */
export function Overview() {
  return (
    <Errored
      fallback={(error, reset) => (
        <div class="overview" role="alert">
          <h1>No overview</h1>
          <p>{reason(error())}</p>
          <Button onClick={reset}>Try again</Button>
        </div>
      )}
    >
      <Loading
        fallback={
          <div class="overview">
            <Spinner label="Asking how the bot is" />
          </div>
        }
      >
        <State />
      </Loading>
    </Errored>
  );
}

function State() {
  const overview = createMemo(() => getOverview());
  const glances = () => overview().glances;
  const isWaiting = () => overview().missing.length > 0;

  return (
    <div class="overview">
      <h1>{state(overview().accounts)}</h1>
      <Show when={isWaiting()}>
        <p>
          The bot connects once it has: {overview().missing.join(", ")}.{" "}
          <a href={SETTINGS}>Open the settings</a>
        </p>
      </Show>
      <ul class="accounts">
        <For each={overview().accounts}>
          {(account) => (
            <AccountLine
              account={account}
              isWaiting={isWaiting()}
              onChange={() => refresh(overview)}
            />
          )}
        </For>
      </ul>
      <Show when={glances().length > 0}>
        <Glances glances={glances()} />
      </Show>
    </div>
  );
}

/** The state of the bot in a few words, which name the service that is down. */
function state(accounts: Account[]) {
  const down = accounts.filter((one) => !one.connected);

  if (down.length === 0) return "Online";
  if (down.length === accounts.length) return "Offline";

  return `Offline on ${down.map((one) => one.service).join(" and ")}`;
}

function AccountLine(props: {
  account: Account;
  /** The bot lacks a setting, so it does not try to connect. */
  isWaiting: boolean;
  onChange: () => void;
}) {
  const identity = () =>
    [props.account.name, props.account.handle].filter(Boolean).join(", ");

  return (
    <li data-down={props.account.connected ? undefined : ""}>
      <strong>{props.account.service}</strong>
      <Show when={identity()}> as {identity()}</Show>
      <Switch>
        <Match when={props.account.connected}>{null}</Match>
        <Match when={props.account.linkable}>
          <LinkAccount
            service={props.account.service}
            onLinked={props.onChange}
          />
        </Match>
        <Match when={props.account.remedy}>
          <p>Not connected: {props.account.remedy}.</p>
          <ConnectAgain onConnected={props.onChange} />
        </Match>
        <Match when={!props.isWaiting}>
          <p>Not connected: the bot tries again by itself.</p>
          <LookAgain onLook={props.onChange} />
        </Match>
      </Switch>
    </li>
  );
}

/** Looks every few seconds whether a bot that connects by itself has done it. */
function LookAgain(props: { onLook: () => void }) {
  onSettled(() => {
    const timer = setInterval(() => props.onLook(), 3_000);

    return () => clearInterval(timer);
  });

  return null;
}

/** The figures in two columns, where those of one feature stay together. */
function Glances(props: { glances: Glance[] }) {
  const shortestFirst = () =>
    props.glances.toSorted((a, b) => a.figures.length - b.figures.length);
  const figures = createMemo(() =>
    shortestFirst().flatMap((glance) =>
      glance.figures.map((figure) => ({ glance, figure })),
    ),
  );

  return (
    <dl class="glances" aria-label="At a glance">
      <For each={figures()}>
        {({ glance, figure }) => (
          <div>
            <dt>
              <Show when={glance.page} fallback={figure.label}>
                <a href={linkTo(glance.feature)}>{figure.label}</a>
              </Show>
            </dt>
            <dd>{figure.value}</dd>
          </div>
        )}
      </For>
    </dl>
  );
}
