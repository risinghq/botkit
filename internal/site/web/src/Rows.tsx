import { Icon } from "@risinghq/ui/solid/icon";
import type { JSX } from "@solidjs/web";
import { ChevronRight } from "lucide";
import { Show } from "solid-js";

import "./Rows.css";

/** A titled list in one frame, which is how every screen shows its things. */
export function RowGroup(props: {
  title?: string;
  about?: JSX.Element;
  children: JSX.Element;
}) {
  return (
    <section class="row-group">
      <Show when={props.title}>
        <h2>{props.title}</h2>
      </Show>
      <Show when={props.about}>
        <p>{props.about}</p>
      </Show>
      <ul>{props.children}</ul>
    </section>
  );
}

/** One thing: its name, its state in a sentence, and what can be done to it. */
export function Row(props: {
  title: string;
  detail?: JSX.Element;
  /** The screen of the thing. The whole row opens it. */
  href?: string;
  /** What sits at the end, such as a switch or a button. */
  end?: JSX.Element;
  /** It belongs to the row above. */
  isPart?: boolean;
  /** It is off, so it steps back. */
  isQuiet?: boolean;
  /** What opens under the row. */
  children?: JSX.Element;
}) {
  return (
    <li
      class="row"
      data-part={props.isPart ? "" : undefined}
      data-quiet={props.isQuiet ? "" : undefined}
    >
      <div class="row-line">
        <div>
          <strong>
            <Show when={props.href} fallback={props.title}>
              <a href={props.href}>
                {props.title}
                <Icon icon={ChevronRight} />
              </a>
            </Show>
          </strong>
          <Show when={props.detail}>
            <p>{props.detail}</p>
          </Show>
        </div>
        <Show when={props.end}>
          <div class="row-end">{props.end}</div>
        </Show>
      </div>
      {props.children}
    </li>
  );
}
