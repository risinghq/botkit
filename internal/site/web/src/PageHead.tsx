import { Icon } from "@risinghq/ui/solid/icon";
import { PageHeader } from "@risinghq/ui/solid/layout";
import type { JSX } from "@solidjs/web";
import { ChevronLeft } from "lucide";
import { Show } from "solid-js";

import "./PageHead.css";

/** What opens every screen: where it is, what it is, and its main control. */
export function PageHead(props: {
  title: string;
  about?: JSX.Element;
  /** The screen that this one was opened from. */
  back?: { title: string; href: string };
  end?: JSX.Element;
}) {
  return (
    <div class="page-head">
      <Show when={props.back}>
        {(back) => (
          <a href={back().href}>
            <Icon icon={ChevronLeft} />
            {back().title}
          </a>
        )}
      </Show>
      <PageHeader
        title={props.title}
        description={props.about}
        actions={props.end}
      />
    </div>
  );
}
