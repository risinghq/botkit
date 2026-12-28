import { Button } from "@risinghq/ui/solid/button";
import { Switch as Toggle } from "@risinghq/ui/solid/checkbox";
import { TextField } from "@risinghq/ui/solid/field";
import { NumberField } from "@risinghq/ui/solid/number-field";
import { PasswordField } from "@risinghq/ui/solid/password-field";
import { Select } from "@risinghq/ui/solid/select";
import { Match, Show, Switch } from "solid-js";

import type { Setting } from "./api.ts";
import "./SettingField.css";

type Props = {
  setting: Setting;
  /** What the operator wants instead, or undefined to leave it as it is. */
  change: string | undefined;
  onChange: (value: string | undefined) => void;
};

/** One setting, in the control that suits its kind. */
export function SettingField(props: Props) {
  return (
    <div class="setting">
      <Switch fallback={<Control {...props} />}>
        <Match when={props.setting.source === "outside"}>
          <Fixed setting={props.setting} />
        </Match>
        <Match when={props.setting.secret}>
          <Secret {...props} />
        </Match>
      </Switch>
      <Show when={props.setting.problem}>
        <p role="alert">
          The saved value is not in use: {props.setting.problem}.
        </p>
      </Show>
    </div>
  );
}

/** The end of a secret that is set, which tells one key from another. */
const ending = (setting: Setting) =>
  setting.hint ? `Set, ends in ${setting.hint}` : "Set";

/** A setting that the website cannot change. */
function Fixed(props: { setting: Setting }) {
  const value = () =>
    props.setting.secret ? ending(props.setting) : props.setting.value;

  return (
    <div class="setting-state">
      <div>
        <h3>{props.setting.title}</h3>
        <p>{value() || "Empty"}</p>
        <p>Set where the bot is installed, so it cannot change here.</p>
      </div>
    </div>
  );
}

function Secret(props: Props) {
  const isSet = () => props.setting.source === "saved";

  return (
    <Show
      when={isSet() && props.change === undefined}
      fallback={
        <>
          <PasswordField
            label={props.setting.title}
            description={
              isSet() && !props.setting.required
                ? `${props.setting.about} Leave it empty to remove it.`
                : props.setting.about
            }
            autoComplete="off"
            required={props.setting.required}
            value={props.change ?? ""}
            onValueChange={(value: string) =>
              props.onChange(value || isSet() ? value : undefined)
            }
          />
          <Show when={isSet()}>
            <Button
              type="button"
              variant="ghost"
              onClick={() => props.onChange(undefined)}
            >
              Keep the one it has
            </Button>
          </Show>
        </>
      }
    >
      <div class="setting-state">
        <div>
          <h3>{props.setting.title}</h3>
          <p>{ending(props.setting)}</p>
        </div>
        <Button
          type="button"
          aria-label={`Change ${props.setting.title}`}
          onClick={() => props.onChange("")}
        >
          Change
        </Button>
      </div>
    </Show>
  );
}

function Control(props: Props) {
  const value = () => props.change ?? props.setting.value;
  const change = (next: string) =>
    props.onChange(next === props.setting.value ? undefined : next);

  return (
    <Switch
      fallback={
        <TextField
          label={props.setting.title}
          description={props.setting.about}
          placeholder={props.setting.default}
          required={props.setting.required}
          value={value()}
          onValueChange={change}
        />
      }
    >
      <Match when={props.setting.choices}>
        {(choices) => (
          <Select
            label={props.setting.title}
            description={props.setting.about}
            options={choices()}
            value={value() || null}
            onValueChange={(next) => change(next ?? "")}
          />
        )}
      </Match>
      <Match when={props.setting.kind === "number"}>
        <NumberField
          label={props.setting.title}
          description={props.setting.about}
          value={value() === "" ? null : Number(value())}
          onValueChange={(next: number | null) =>
            change(next === null ? "" : String(next))
          }
        />
      </Match>
      <Match when={props.setting.kind === "switch"}>
        <Toggle
          checked={value() === "true"}
          onCheckedChange={(on: boolean) => change(String(on))}
        >
          {props.setting.title}
        </Toggle>
        <p class="setting-about">{props.setting.about}</p>
      </Match>
    </Switch>
  );
}
