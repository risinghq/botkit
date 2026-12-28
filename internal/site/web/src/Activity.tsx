import { For, Show, createMemo } from "solid-js";

import type { ActiveChat, Activity } from "./api.ts";
import { DayBars } from "./DayBars.tsx";
import { CHATS } from "./route.ts";
import { ago, lastDays } from "./words.ts";
import "./Activity.css";

const DAYS = 14;
const SHOWN_CHATS = 8;

/** How much the bot has answered lately, day by day. */
export function Answers(props: {
  activity: Activity;
  /** The operator chooses the chats of the bot on a page of its own. */
  hasChats: boolean;
}) {
  const bars = createMemo(() => lastDays(props.activity.hours, DAYS));
  const total = () => bars().reduce((sum, bar) => sum + bar.amount, 0);

  return (
    <section class="answers">
      <h2>
        <strong>{total().toLocaleString("en")}</strong>
        {total() === 1 ? "answer" : "answers"} in the last {DAYS} days
      </h2>
      <Show
        when={total() > 0}
        fallback={
          <p>
            Tag the bot in one of{" "}
            <Show when={props.hasChats} fallback="its chats">
              <a href={CHATS}>its chats</a>
            </Show>{" "}
            and ask it something. Its answers show here.
          </p>
        }
      >
        <DayBars
          label="Answers"
          days={{ unit: "", decimals: 0, bars: bars() }}
        />
      </Show>
    </section>
  );
}

/** The chats with the most answers. */
export function BusyChats(props: { chats: ActiveChat[] }) {
  const busiest = createMemo(() =>
    [...props.chats].sort((one, other) => other.answers - one.answers),
  );
  const most = () => busiest()[0]?.answers ?? 1;
  const others = () => busiest().length - SHOWN_CHATS;

  return (
    <section class="busy">
      <h2>Where it answers</h2>
      <ol>
        <For each={busiest().slice(0, SHOWN_CHATS)}>
          {(chat) => (
            <li style={{ "--share": chat.answers / most() }}>
              <span>{chat.name}</span>
              <time datetime={chat.last}>{ago(chat.last)}</time>
              <strong>{chat.answers.toLocaleString("en")}</strong>
            </li>
          )}
        </For>
      </ol>
      <Show when={others() > 0}>
        <p>And {others()} more.</p>
      </Show>
    </section>
  );
}
