import { Button } from "@risinghq/ui/solid/button";
import { Status } from "@risinghq/ui/solid/elements";
import {
  Errored,
  For,
  Loading,
  Show,
  createMemo,
  refresh,
  type Accessor,
} from "solid-js";

import { getSettings, type SettingGroup } from "./api.ts";
import { PageHead } from "./PageHead.tsx";
import { SETTINGS, linkToSettings, settingGroup } from "./route.ts";
import { Row, RowGroup } from "./Rows.tsx";
import { SettingsForm } from "./SettingsForm.tsx";
import { ListWaits } from "./Waits.tsx";
import { listed, reason } from "./words.ts";

/** What the operator decides about the bot: the subjects, or the open one. */
export function Settings() {
  return (
    <Errored
      fallback={(error, reset) => (
        <div role="alert">
          <PageHead title="Settings" />
          <p>{reason(error())}</p>
          <Button onClick={reset}>Try again</Button>
        </div>
      )}
    >
      <Loading fallback={<ListWaits label="Asking for the settings" />}>
        <Subjects />
      </Loading>
    </Errored>
  );
}

function Subjects() {
  const groups = createMemo(() => getSettings());
  const open = createMemo(() =>
    groups().find((one) => one.title === settingGroup()),
  );

  return (
    <Show when={open()} fallback={<SubjectList groups={groups} />}>
      {(group) => (
        <>
          <PageHead
            title={group().title}
            back={{ title: "Settings", href: SETTINGS }}
          />
          <SettingsForm group={group()} onSaved={() => refresh(groups)} />
        </>
      )}
    </Show>
  );
}

const NAMED = 3;

/** The first few names, and how many more there are. */
const inShort = (names: string[]) =>
  names.length > NAMED + 1
    ? `${names.slice(0, NAMED).join(", ")} and ${names.length - NAMED} more`
    : listed(names);

function SubjectList(props: { groups: Accessor<SettingGroup[]> }) {
  return (
    <>
      <PageHead title="Settings" />
      <RowGroup>
        <For each={props.groups()} keyed={(group) => group.title}>
          {(group) => (
            <Row
              title={group().title}
              detail={inShort(group().settings.map((one) => one.title))}
              href={linkToSettings(group().title)}
              end={
                group().settings.some((one) => one.missing) && (
                  <Status tone="warning">Missing</Status>
                )
              }
            />
          )}
        </For>
      </RowGroup>
    </>
  );
}
