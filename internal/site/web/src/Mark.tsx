import { Avatar } from "@risinghq/ui/solid/avatar";
import { Show } from "solid-js";

import { brand } from "./brand.ts";
import "./Mark.css";

/** The mark of the bot, or its initial. Its name stands beside it. */
export function Mark(props: { bot: string; size?: "lg" }) {
  return (
    <span class="mark" data-size={props.size}>
      <Show when={brand?.mark} fallback={<Avatar name={props.bot} />}>
        {(source) => <img src={source()} alt="" />}
      </Show>
    </span>
  );
}
