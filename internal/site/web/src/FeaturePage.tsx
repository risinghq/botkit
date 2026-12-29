import { Switch } from "@risinghq/ui/solid/checkbox";
import { SegmentedControl } from "@risinghq/ui/solid/choice";
import {
  For,
  Loading,
  Show,
  createMemo,
  createSignal,
  refresh,
} from "solid-js";

import { getPage, hasSwitch, type Feature } from "./api.ts";
import { PageHead } from "./PageHead.tsx";
import { FEATURES, PROMOTED, linkTo } from "./route.ts";
import { SectionView } from "./SectionView.tsx";
import { ListWaits } from "./Waits.tsx";
import { hoursLong, titled } from "./words.ts";

/** One feature: its switch, and what it keeps. */
export function FeaturePage(props: {
  feature: Feature;
  onTurn: (name: string, on: boolean) => void;
}) {
  const name = createMemo(() => props.feature.name);
  const isPlace = () => PROMOTED.includes(linkTo(name()));
  const about = () =>
    props.feature.needs
      ? `${props.feature.about} Needs ${props.feature.needs}.`
      : props.feature.about;

  return (
    <>
      <PageHead
        title={titled(name())}
        about={about()}
        back={isPlace() ? undefined : { title: "Features", href: FEATURES }}
        end={
          hasSwitch(props.feature) && (
            <Switch
              checked={props.feature.on}
              onCheckedChange={(on: boolean) => props.onTurn(name(), on)}
            >
              {props.feature.on ? "On" : "Off"}
            </Switch>
          )
        }
      />
      <Show when={props.feature.page}>
        <Loading on={name()} fallback={<ListWaits label="Reading" />}>
          <Sections feature={name()} />
        </Loading>
      </Show>
    </>
  );
}

function Sections(props: { feature: string }) {
  const [hours, setHours] = createSignal<number>();
  const page = createMemo(() => getPage(props.feature, hours()));

  return (
    <>
      <Show when={page().periods}>
        {(periods) => (
          <SegmentedControl
            aria-label="How far back to look"
            options={periods().map((count) => ({
              value: String(count),
              label: hoursLong(count),
            }))}
            value={String(page().period)}
            onValueChange={(value) => value && setHours(Number(value))}
          />
        )}
      </Show>
      <For each={page().sections} keyed={(one) => one.title}>
        {(section) => (
          <SectionView
            feature={props.feature}
            section={section()}
            chats={page().chats ?? []}
            onChange={() => refresh(page)}
          />
        )}
      </For>
    </>
  );
}
