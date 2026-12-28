import { Button } from "@risinghq/ui/solid/button";
import { Spinner } from "@risinghq/ui/solid/elements";
import { TextField } from "@risinghq/ui/solid/field";
import { Match, Show, Switch, createSignal, onSettled } from "solid-js";

import {
  connectAgain,
  getLinking,
  startLinking,
  stopLinking,
  type Linking,
} from "./api.ts";
import { reason } from "./words.ts";
import "./LinkAccount.css";

const PAUSE = 1_500;

/** How long the bot may stay silent while it starts again. */
const RESTART = 20_000;

const pause = () => new Promise((resolve) => setTimeout(resolve, PAUSE));

const isRunning = (one: Linking) =>
  one.phase !== "idle" && one.phase !== "failed";

/** Gives the bot an account on a service, which lets it in from its phone. */
export function LinkAccount(props: { service: string; onLinked: () => void }) {
  const [linking, setLinking] = createSignal<Linking>({ phase: "idle" });
  const [error, setError] = createSignal("");
  let isGone = false;
  let isFollowing = false;

  /**
   * Shows each step until the attempt ends. A bot that has linked an account
   * starts again, and then knows of no attempt.
   */
  const follow = async () => {
    if (isFollowing) return;
    isFollowing = true;

    let heard = performance.now();
    let wasRunning = false;

    while (!isGone) {
      try {
        const next = await getLinking();

        heard = performance.now();
        setLinking(next);

        if (!isRunning(next)) {
          if (wasRunning && next.phase === "idle") props.onLinked();
          break;
        }

        wasRunning = true;
      } catch (failure) {
        if (performance.now() - heard > RESTART) {
          setLinking({ phase: "idle" });
          setError(reason(failure));
          break;
        }
      }

      await pause();
    }

    isFollowing = false;
  };

  const start = async (phone: string) => {
    setError("");

    try {
      setLinking(await startLinking({ service: props.service, phone }));
      void follow();
    } catch (failure) {
      setError(reason(failure));
    }
  };

  const cancel = async () => {
    try {
      setLinking(await stopLinking());
    } catch (failure) {
      setError(reason(failure));
    }
  };

  onSettled(() => {
    void follow();

    return () => {
      isGone = true;
    };
  });

  return (
    <section class="link-account" aria-label={`Link ${props.service}`}>
      <Switch
        fallback={
          <Choice
            service={props.service}
            problem={error() || linking().why}
            onStart={start}
          />
        }
      >
        <Match when={linking().phase === "asking"}>
          <Spinner label={`Asking ${props.service} for a code`} />
        </Match>
        <Match when={linking().phase === "waiting"}>
          <Code linking={linking()} onCancel={cancel} />
        </Match>
        <Match when={isRunning(linking())}>
          <Spinner label="The phone accepted. The bot is connecting" />
        </Match>
      </Switch>
    </section>
  );
}

function Choice(props: {
  service: string;
  problem?: string;
  onStart: (phone: string) => Promise<void>;
}) {
  const [phone, setPhone] = createSignal("");

  const submit = (event: SubmitEvent) => {
    event.preventDefault();
    void props.onStart(phone().replace(/[^\d+]/g, ""));
  };

  return (
    <>
      <h2>Link a {props.service} account</h2>
      <p>
        The bot reads and answers as this account, so give it a number of its
        own if you can.
      </p>
      <Show when={props.problem}>
        <p role="alert">{props.problem}</p>
      </Show>
      <div class="link-ways">
        <div>
          <h3>With another screen</h3>
          <p>Scan a code with the phone that has the account.</p>
          <Button variant="primary" onClick={() => void props.onStart("")}>
            Show the code
          </Button>
        </div>
        <form onSubmit={submit}>
          <h3>Only with the phone</h3>
          <TextField
            label="Number of the account"
            description="With the code of the country, such as +51 999 999 999"
            type="tel"
            autocomplete="tel"
            required
            value={phone()}
            onValueChange={setPhone}
          />
          <Button type="submit">Get a code to type</Button>
        </form>
      </div>
    </>
  );
}

function Code(props: { linking: Linking; onCancel: () => void }) {
  return (
    <div class="link-code">
      <Show
        when={props.linking.picture}
        fallback={<output>{props.linking.code}</output>}
      >
        {(picture) => <img src={picture()} alt="The code to scan" />}
      </Show>
      <div>
        <h2>
          {props.linking.picture
            ? "Scan this code"
            : "Type this code on the phone"}
        </h2>
        <ol>
          <li>Open {props.linking.service} and go to Settings.</li>
          <li>Open Linked devices and press Link a device.</li>
          <li>
            {props.linking.picture
              ? "Point the phone at this code."
              : "Press Link with phone number and type the code."}
          </li>
        </ol>
        <Button onClick={props.onCancel}>Cancel</Button>
      </div>
    </div>
  );
}

/** For an account that stopped until someone solves what its remedy says. */
export function ConnectAgain(props: { onConnected: () => void }) {
  const [isBusy, setBusy] = createSignal(false);

  const connect = async () => {
    if (isBusy()) return;
    setBusy(true);

    // The bot may close before it answers. The overview says how it went.
    await connectAgain().catch(() => {});

    const started = performance.now();
    let isBack = false;

    while (!isBack && performance.now() - started < RESTART) {
      await pause();
      isBack = await getLinking().then(
        () => true,
        () => false,
      );
    }

    setBusy(false);
    props.onConnected();
  };

  return (
    <Button onClick={connect} aria-busy={isBusy() ? "true" : undefined}>
      Connect again
    </Button>
  );
}
