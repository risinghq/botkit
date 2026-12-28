import { Switch } from "@risinghq/ui/solid/checkbox";
import { Spinner } from "@risinghq/ui/solid/elements";
import { For, Loading, Show, createMemo, refresh } from "solid-js";

import { getPage, hasSwitch, type Feature } from "./api.ts";
import { PageHead } from "./PageHead.tsx";
import { CHATS, FEATURES, linkTo } from "./route.ts";
import { SectionView } from "./SectionView.tsx";
import { titled } from "./words.ts";

/** One feature: its switch, and what it keeps. */
export function FeaturePage(props: {
  feature: Feature;
  onTurn: (name: string, on: boolean) => void;
}) {
  const name = createMemo(() => props.feature.name);
  const isPlace = () => linkTo(name()) === CHATS;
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
        <Loading on={name()} fallback={<Spinner label="Reading" />}>
          <Sections feature={name()} />
        </Loading>
      </Show>
    </>
  );
}

function Sections(props: { feature: string }) {
  const page = createMemo(() => getPage(props.feature));

  return (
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
  );
}
