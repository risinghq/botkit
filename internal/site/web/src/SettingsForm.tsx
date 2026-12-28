import { Button } from "@risinghq/ui/solid/button";
import { Card, CardContent, CardFooter } from "@risinghq/ui/solid/elements";
import { toast } from "@risinghq/ui/solid/overlay";
import { For, Show, createSignal, createStore, snapshot } from "solid-js";

import { saveSettings, type SettingGroup } from "./api.ts";
import { isBack } from "./restart.ts";
import { SettingField } from "./SettingField.tsx";
import { reason } from "./words.ts";
import "./SettingsForm.css";

/** The settings of one subject, which are saved together. */
export function SettingsForm(props: {
  group: SettingGroup;
  onSaved: () => void;
}) {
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
    <form class="settings-form" onSubmit={submit}>
      <Card>
        <CardContent>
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
        </CardContent>
        <Show when={canChange()}>
          <CardFooter>
            <p>
              {isBusy()
                ? "Saving. The bot is restarting."
                : "Saving restarts the bot for a few seconds."}
            </p>
            <Show when={isChanged() && !isBusy()}>
              <Button type="button" variant="ghost" onClick={forget}>
                Undo
              </Button>
            </Show>
            <Button
              type="submit"
              variant="primary"
              disabled={!isChanged()}
              aria-busy={isBusy() ? "true" : undefined}
            >
              Save
            </Button>
          </CardFooter>
        </Show>
      </Card>
    </form>
  );
}
