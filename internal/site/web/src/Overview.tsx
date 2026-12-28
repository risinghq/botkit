import { Avatar } from "@risinghq/ui/solid/avatar";
import { Button } from "@risinghq/ui/solid/button";
import { Status } from "@risinghq/ui/solid/elements";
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

import { Answers, BusyChats } from "./Activity.tsx";
import {
  getOverview,
  type Account,
  type Glance,
  type Overview as State,
} from "./api.ts";
import { ConnectAgain, LinkAccount } from "./LinkAccount.tsx";
import { linkTo, linkToSettings } from "./route.ts";
import { Row, RowGroup } from "./Rows.tsx";
import { OverviewWaits } from "./Waits.tsx";
import { listed, reason, titled } from "./words.ts";
import "./Overview.css";

/** Whether the bot is fine, and what it has done. */
export function Overview(props: { bot: string; hasChats: boolean }) {
  return (
    <div class="overview">
      <Errored
        fallback={(error, reset) => (
          <div role="alert">
            <p>{reason(error())}</p>
            <Button onClick={reset}>Try again</Button>
          </div>
        )}
      >
        <Loading fallback={<OverviewWaits />}>
          <Report bot={props.bot} hasChats={props.hasChats} />
        </Loading>
      </Errored>
    </div>
  );
}

const isOnline = (state: State) =>
  state.missing.length === 0 && state.accounts.every((one) => one.connected);

/** Something is wrong that the bot cannot mend by itself. */
const needsOperator = (state: State) =>
  state.missing.length > 0 ||
  state.accounts.some((one) => one.linkable || one.remedy);

function Report(props: { bot: string; hasChats: boolean }) {
  const overview = createMemo(() => getOverview());
  const missing = () => overview().missing;
  const chats = () => overview().activity.chats;

  return (
    <>
      <Head bot={props.bot} state={overview()} />
      <Show when={missing().length > 0}>
        <RowGroup
          title="Finish the setup"
          about="The bot does not connect without these."
        >
          <For each={missing()}>
            {(one) => (
              <Row
                title={one.title}
                href={linkToSettings(one.group)}
                end={<Status tone="warning">Missing</Status>}
              />
            )}
          </For>
        </RowGroup>
      </Show>
      <Show when={!isOnline(overview())}>
        <RowGroup title="Accounts">
          <For each={overview().accounts}>
            {(account) => (
              <AccountRow
                account={account}
                isWaiting={missing().length > 0}
                onChange={() => refresh(overview)}
              />
            )}
          </For>
        </RowGroup>
      </Show>
      <Show when={isOnline(overview()) || chats().length > 0}>
        <Answers activity={overview().activity} hasChats={props.hasChats} />
      </Show>
      <div class="overview-pair">
        <Show when={chats().length > 0}>
          <BusyChats chats={chats()} />
        </Show>
        <Show when={overview().glances.length > 0}>
          <Kept glances={overview().glances} />
        </Show>
      </div>
    </>
  );
}

/** Which bot it is, and whether it is online, as whom. */
function Head(props: { bot: string; state: State }) {
  const accounts = () => props.state.accounts;

  return (
    <header class="overview-head">
      <Avatar name={props.bot} />
      <h1>{titled(props.bot)}</h1>
      <p>
        <Switch fallback={<Status tone="danger">Offline, trying again</Status>}>
          <Match when={isOnline(props.state)}>
            <Status tone="success">
              Online on {listed(accounts().map((one) => one.service))}
            </Status>
            <Show when={accounts().length === 1}>
              <span>{identity(accounts()[0])}</span>
            </Show>
          </Match>
          <Match when={needsOperator(props.state)}>
            <Status tone="warning">Needs you</Status>
          </Match>
        </Switch>
      </p>
    </header>
  );
}

const identity = (account?: Account) =>
  [account?.name, account?.handle].filter(Boolean).join(", ");

function AccountRow(props: {
  account: Account;
  /** The bot lacks a setting, so it does not try to connect. */
  isWaiting: boolean;
  onChange: () => void;
}) {
  const isTrying = () =>
    !props.account.connected &&
    !props.account.linkable &&
    !props.account.remedy &&
    !props.isWaiting;

  const detail = () => {
    const who = identity(props.account);

    if (props.account.linkable) return "The bot has no account here yet.";
    if (props.account.connected) return who;
    if (props.account.remedy) return `Needs you: ${props.account.remedy}.`;
    if (props.isWaiting) return who || "Waits for the setup.";

    return "The bot tries again by itself.";
  };

  return (
    <Row
      title={props.account.service}
      detail={detail()}
      end={
        <>
          <Switch fallback={<Status tone="danger">Offline</Status>}>
            <Match when={props.account.linkable}>
              <Status tone="warning">Not linked</Status>
            </Match>
            <Match when={props.account.connected}>
              <Status tone="success">Online</Status>
            </Match>
          </Switch>
          <Show when={props.account.remedy && !props.account.linkable}>
            <ConnectAgain onConnected={props.onChange} />
          </Show>
        </>
      }
    >
      <Switch>
        <Match when={props.account.linkable}>
          <LinkAccount
            service={props.account.service}
            onLinked={props.onChange}
          />
        </Match>
        <Match when={isTrying()}>
          <LookAgain onLook={props.onChange} />
        </Match>
      </Switch>
    </Row>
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

/** What the features say of themselves. */
function Kept(props: { glances: Glance[] }) {
  return (
    <section class="kept">
      <h2>What it keeps</h2>
      <dl>
        <For each={props.glances}>
          {(glance) => (
            <For each={glance.figures}>
              {(figure) => (
                <div>
                  <dt>
                    <Show when={glance.page} fallback={figure.label}>
                      <a href={linkTo(glance.feature)}>{figure.label}</a>
                    </Show>
                    {/* One figure names its feature; several need the name. */}
                    <Show when={glance.figures.length > 1}>
                      <small>{titled(glance.feature)}</small>
                    </Show>
                  </dt>
                  <dd>{figure.value}</dd>
                </div>
              )}
            </For>
          )}
        </For>
      </dl>
    </section>
  );
}
