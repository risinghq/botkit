import { Switch } from "@risinghq/ui/solid/checkbox";
import { For, Show, createMemo } from "solid-js";

import { hasSwitch, type Feature } from "./api.ts";
import { PageHead } from "./PageHead.tsx";
import { linkTo } from "./route.ts";
import { Row, RowGroup } from "./Rows.tsx";
import { titled } from "./words.ts";

type Turn = (name: string, on: boolean) => void;

/** Everything the bot can do: with a switch, not set up yet, and always on. */
export function FeatureList(props: { features: Feature[]; onTurn: Turn }) {
  const wholes = createMemo(() => props.features.filter((one) => !one.of));
  const switched = () => wholes().filter(hasSwitch);
  const on = () => switched().filter((one) => one.on).length;

  return (
    <>
      <PageHead
        title="Features"
        about={`${on()} of ${switched().length} are on. A change works at once, in every chat.`}
      />
      <FeatureGroup
        wholes={switched()}
        features={props.features}
        onTurn={props.onTurn}
      />
      <FeatureGroup
        title="Not set up"
        wholes={wholes().filter((one) => one.needs)}
        features={props.features}
        onTurn={props.onTurn}
      />
      <FeatureGroup
        title="Always on"
        wholes={wholes().filter((one) => one.fixed && !one.needs)}
        features={props.features}
        onTurn={props.onTurn}
      />
    </>
  );
}

function FeatureGroup(props: {
  title?: string;
  wholes: Feature[];
  /** All features, for the parts of each whole. */
  features: Feature[];
  onTurn: Turn;
}) {
  const partsOf = (whole: Feature) =>
    props.features.filter((one) => one.of === whole.name);

  return (
    <Show when={props.wholes.length > 0}>
      <RowGroup title={props.title}>
        <For each={props.wholes} keyed={(one) => one.name}>
          {(whole) => (
            <>
              <FeatureRow feature={whole()} isAble onTurn={props.onTurn} />
              <For each={partsOf(whole())} keyed={(one) => one.name}>
                {(part) => (
                  <FeatureRow
                    feature={part()}
                    isAble={whole().on}
                    onTurn={props.onTurn}
                  />
                )}
              </For>
            </>
          )}
        </For>
      </RowGroup>
    </Show>
  );
}

function FeatureRow(props: {
  feature: Feature;
  /** False for a part whose whole is off, which does nothing either way. */
  isAble: boolean;
  onTurn: Turn;
}) {
  const name = () => titled(props.feature.name);
  const detail = () =>
    props.feature.needs
      ? `${props.feature.about} Needs ${props.feature.needs}.`
      : props.feature.about;

  return (
    <Row
      title={name()}
      detail={detail()}
      href={props.feature.page ? linkTo(props.feature.name) : undefined}
      isPart={!!props.feature.of}
      isQuiet={!props.feature.on || !props.isAble}
      end={
        hasSwitch(props.feature) && (
          <Switch
            aria-label={name()}
            checked={props.feature.on}
            onCheckedChange={(on: boolean) =>
              props.onTurn(props.feature.name, on)
            }
          />
        )
      }
    />
  );
}
