import { Button } from "@risinghq/ui/solid/button";
import { Spinner } from "@risinghq/ui/solid/elements";
import { toast } from "@risinghq/ui/solid/overlay";
import {
  Errored,
  For,
  Loading,
  Show,
  createMemo,
  createSignal,
  createStore,
  refresh,
  snapshot,
} from "solid-js";

import { getSettings, saveSettings, type SettingGroup } from "./api.ts";
import { isBack } from "./restart.ts";
import { SettingField } from "./SettingField.tsx";
import { reason } from "./words.ts";
import "./Settings.css";

/** What the operator decides about the bot, one form for each subject. */
export function Settings() {
  return (
    <div class="settings">
      <h1>Settings</h1>
      <p>The bot restarts to use what you save, which takes a few seconds.</p>
      <Errored
        fallback={(error, reset) => (
          <div role="alert">
            <p>{reason(error())}</p>
            <Button onClick={reset}>Try again</Button>
          </div>
        )}
      >
        <Loading fallback={<Spinner label="Asking for the settings" />}>
          <Groups />
        </Loading>
      </Errored>
    </div>
  );
}

const isWaiting = (group: SettingGroup) =>
  group.settings.some((one) => one.missing);

function Groups() {
  const groups = createMemo(() => getSettings());
  const waitingFirst = () =>
    groups().toSorted((a, b) => Number(isWaiting(b)) - Number(isWaiting(a)));

  return (
    <For each={waitingFirst()} keyed={(group) => group.title}>
      {(group) => <GroupForm group={group()} onSaved={() => refresh(groups)} />}
    </For>
  );
}

function GroupForm(props: { group: SettingGroup; onSaved: () => void }) {
  const [changes, setChanges] = createStore<Record<string, string>>({});
  const [error, setError] = createSignal("");
  const [isBusy, setBusy] = createSignal(false);

  const isChanged = () => Object.keys(changes).length > 0;
  const canChange = () =>
    props.group.settings.some((one) => one.source !== "outside");

  const change = (key: string, value: string | undefined) =>
    setChanges((draft) => {
      if (value === undefined) delete draft[key];
      else draft[key] = value;
    });

  const forget = () =>
    setChanges((draft) => {
      for (const key of Object.keys(draft)) delete draft[key];
    });

  const submit = async (event: SubmitEvent) => {
    event.preventDefault();
    if (isBusy() || !isChanged()) return;

    setBusy(true);
    setError("");

    try {
      await saveSettings(snapshot(changes));

      if (await isBack()) {
        forget();
        toast.success(`${props.group.title}: saved`);
        props.onSaved();
      } else {
        setError("Saved, but the bot has not come back. Its log says why.");
      }
    } catch (failure) {
      setError(reason(failure));
    }

    setBusy(false);
  };

  return (
    <form class="setting-group" onSubmit={submit}>
      <h2>{props.group.title}</h2>
      <div>
        <For each={props.group.settings} keyed={(one) => one.key}>
          {(setting) => (
            <SettingField
              setting={setting()}
              change={changes[setting().key]}
              onChange={(value) => change(setting().key, value)}
            />
          )}
        </For>
        <p role="alert">{error()}</p>
        <Show when={canChange()}>
          <footer>
            <Button
              type="submit"
              variant="primary"
              disabled={!isChanged()}
              aria-busy={isBusy() ? "true" : undefined}
            >
              Save
            </Button>
            <Show when={isChanged() && !isBusy()}>
              <Button type="button" variant="ghost" onClick={forget}>
                Undo
              </Button>
            </Show>
          </footer>
        </Show>
      </div>
    </form>
  );
}
