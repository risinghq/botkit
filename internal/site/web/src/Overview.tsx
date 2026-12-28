import { Button } from "@risinghq/ui/solid/button";
import { Spinner, Status } from "@risinghq/ui/solid/elements";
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
import { PageHead } from "./PageHead.tsx";
import { linkTo, linkToSettings } from "./route.ts";
import { Row, RowGroup } from "./Rows.tsx";
import { reason, titled } from "./words.ts";
import "./Overview.css";

/** Whether the bot is online, as whom, and what it has done and kept. */
export function Overview() {
  return (
    <>
      <PageHead title="Overview" />
      <Errored
        fallback={(error, reset) => (
          <div role="alert">
            <p>{reason(error())}</p>
            <Button onClick={reset}>Try again</Button>
          </div>
        )}
      >
        <Loading fallback={<Spinner label="Asking how the bot is" />}>
          <State />
        </Loading>
      </Errored>
    </>
  );
}

function State() {
  const overview = createMemo(() => getOverview());
  const missing = () => overview().missing;

  return (
    <>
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
      <Show when={overview().glances.length > 0}>
        <RowGroup title="Activity">
          <For each={overview().glances}>
            {(glance) => <GlanceRow glance={glance} />}
          </For>
        </RowGroup>
      </Show>
    </>
  );
}

function AccountRow(props: {
  account: Account;
  /** The bot lacks a setting, so it does not try to connect. */
  isWaiting: boolean;
  onChange: () => void;
}) {
  const identity = () =>
    [props.account.name, props.account.handle].filter(Boolean).join(", ");
  const isTrying = () =>
    !props.account.connected &&
    !props.account.linkable &&
    !props.account.remedy &&
    !props.isWaiting;

  const detail = () => {
    if (props.account.linkable) return "The bot has no account here yet.";
    if (props.account.connected) return identity();
    if (props.account.remedy) return `Needs you: ${props.account.remedy}.`;
    if (props.isWaiting) return identity() || "Waits for the setup.";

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

function GlanceRow(props: { glance: Glance }) {
  return (
    <Row
      title={titled(props.glance.feature)}
      href={props.glance.page ? linkTo(props.glance.feature) : undefined}
      end={
        <dl class="glance">
          <For each={props.glance.figures}>
            {(figure) => (
              <div>
                <dt>{figure.label}</dt>
                <dd>{figure.value}</dd>
              </div>
            )}
          </For>
        </dl>
      }
    />
  );
}
