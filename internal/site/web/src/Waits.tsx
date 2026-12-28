import { Skeleton } from "@risinghq/ui/solid/elements";
import { For } from "solid-js";

import "./Waits.css";

/** The shape of a list while the bot reads it. */
export function ListWaits(props: { label: string; rows?: number }) {
  return (
    <div class="list-waits" role="status" aria-label={props.label}>
      <For each={Array.from({ length: props.rows ?? 4 })}>
        {() => (
          <div>
            <Skeleton />
            <Skeleton />
          </div>
        )}
      </For>
    </div>
  );
}

/** The shape of the overview while the bot reads it. */
export function OverviewWaits() {
  return (
    <div
      class="overview-waits"
      role="status"
      aria-label="Asking how the bot is"
    >
      <Skeleton />
      <Skeleton />
      <Skeleton />
    </div>
  );
}
