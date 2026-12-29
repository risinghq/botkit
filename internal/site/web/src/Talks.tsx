import { Button } from "@risinghq/ui/solid/button";
import { Badge } from "@risinghq/ui/solid/elements";
import { For, Show, createMemo, createSignal } from "solid-js";

import type { Action, Talk } from "./api.ts";
import { shown } from "./words.ts";
import "./Talks.css";

/** How many conversations show at first, and with each press for more. */
const BATCH = 20;

const texts = (talk: Talk) => [talk.title, talk.asked, talk.answered];

type OnAct = (action: Action, talk: Talk) => void;

/** Conversations to read, with the ones that need a look one press away. */
export function Talks(props: {
  label: string;
  talks: Talk[];
  actions?: Action[];
  onAct: OnAct;
}) {
  const [query, setQuery] = createSignal("");
  const [onlyMarked, setOnlyMarked] = createSignal(false);
  const [limit, setLimit] = createSignal(BATCH);

  const marked = createMemo(
    () => props.talks.filter((talk) => talk.marks?.length).length,
  );
  const found = createMemo(() => {
    const wanted = query().trim().toLowerCase();

    return props.talks.filter(
      (talk) =>
        (!onlyMarked() || talk.marks?.length) &&
        texts(talk).some((text) => text.toLowerCase().includes(wanted)),
    );
  });

  return (
    <div class="talks">
      <div class="talks-bar">
        <input
          type="search"
          data-slot="input"
          aria-label={`Search ${props.label.toLowerCase()}`}
          placeholder="Search a word or a person"
          value={query()}
          onInput={(event) => setQuery(event.currentTarget.value)}
        />
        <Show when={marked() > 0 || onlyMarked()}>
          <Button
            variant={onlyMarked() ? "primary" : "secondary"}
            aria-pressed={onlyMarked() ? "true" : "false"}
            onClick={() => setOnlyMarked((only) => !only)}
          >
            Needs a look ({marked()})
          </Button>
        </Show>
      </div>

      <Show
        when={found().length > 0}
        fallback={<p class="part-empty">Nothing matches.</p>}
      >
        <ol>
          <For each={found().slice(0, limit())} keyed={(talk) => talk.id}>
            {(talk) => (
              <TalkItem
                talk={talk()}
                actions={props.actions}
                onAct={props.onAct}
              />
            )}
          </For>
        </ol>
      </Show>

      <Show when={found().length > limit()}>
        <Button
          variant="secondary"
          onClick={() => setLimit((count) => count + BATCH)}
        >
          Show more ({found().length - limit()} left)
        </Button>
      </Show>
    </div>
  );
}

function TalkItem(props: { talk: Talk; actions?: Action[]; onAct: OnAct }) {
  const actions = createMemo(() =>
    (props.actions ?? []).filter(
      (action) => !props.talk.hidden?.includes(action.label),
    ),
  );
  const isChosen = (action: Action) => props.talk.chosen === action.label;

  return (
    <li class="talk">
      <header>
        <strong>{props.talk.title}</strong>
        <time datetime={props.talk.at.at}>{shown(props.talk.at)}</time>
      </header>
      <Show when={props.talk.marks?.length}>
        <ul class="talk-marks">
          <For each={props.talk.marks ?? []}>
            {(mark) => (
              <li>
                <Badge tone="warning">{mark}</Badge>
              </li>
            )}
          </For>
        </ul>
      </Show>
      <p class="talk-asked">{props.talk.asked}</p>
      <Show
        when={props.talk.answered}
        fallback={<p class="talk-none">No answer went out.</p>}
      >
        <p class="talk-answered">{props.talk.answered}</p>
      </Show>
      <Show when={actions().length > 0}>
        <div class="talk-actions">
          <For each={actions()} keyed={(action) => action.label}>
            {(action) => (
              <Button
                variant={isChosen(action()) ? "primary" : "secondary"}
                aria-pressed={isChosen(action()) ? "true" : "false"}
                onClick={() => props.onAct(action(), props.talk)}
              >
                {action().label}
              </Button>
            )}
          </For>
        </div>
      </Show>
      <details>
        <summary>Details</summary>
        <ul>
          <For each={props.talk.steps ?? []}>{(step) => <li>{step}</li>}</For>
          <li>{props.talk.detail}</li>
        </ul>
      </details>
    </li>
  );
}
