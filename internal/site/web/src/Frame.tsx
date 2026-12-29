import { Button } from "@risinghq/ui/solid/button";
import { Icon, type IconNode } from "@risinghq/ui/solid/icon";
import { SchemeToggle } from "@risinghq/ui/solid/prefs";
import {
  AppShell,
  Logo,
  Main,
  Sidebar,
  SidebarLink,
  SidebarSection,
  SkipLink,
  TabBar,
  TabBarLink,
  Topbar,
} from "@risinghq/ui/solid/shell";
import type { JSX } from "@solidjs/web";
import {
  Activity,
  ArrowLeftRight,
  LayoutDashboard,
  MessagesSquare,
  ScrollText,
  Settings2,
  ToggleRight,
} from "lucide";
import { For, createMemo } from "solid-js";

import { Mark } from "./Mark.tsx";
import {
  ANSWERS,
  CHATS,
  FEATURES,
  HOME,
  MOVE,
  REPORT,
  SETTINGS,
  place,
} from "./route.ts";
import { titled } from "./words.ts";
import "./Frame.css";

type Place = {
  title: string;
  href: string;
  icon: IconNode;
  /** Too rare for the tabs of a phone, which has it in the menu. */
  isRare?: boolean;
};

/** The way around the website, beside the open screen. */
export function Frame(props: {
  bot: string;
  /** The addresses of the features of this bot that have a place here. */
  promoted: string[];
  /** Things can go from one chat to another. */
  moves?: boolean;
  onLeave: () => void;
  children: JSX.Element;
}) {
  const has = (address: string) => props.promoted.includes(address);

  const places = createMemo(() => {
    const all: (Place | false | undefined)[] = [
      { title: "Overview", href: HOME, icon: LayoutDashboard },
      has(ANSWERS) && { title: "Answers", href: ANSWERS, icon: ScrollText },
      has(REPORT) && {
        title: "Report",
        href: REPORT,
        icon: Activity,
        isRare: true,
      },
      has(CHATS) && { title: "Chats", href: CHATS, icon: MessagesSquare },
      { title: "Features", href: FEATURES, icon: ToggleRight },
      props.moves && {
        title: "Move data",
        href: MOVE,
        icon: ArrowLeftRight,
        isRare: true,
      },
      { title: "Settings", href: SETTINGS, icon: Settings2 },
    ];

    return all.filter((one) => !!one);
  });

  return (
    <>
      <SkipLink />
      <AppShell frame="viewport">
        <Sidebar>
          <header>
            <Logo href={HOME}>
              <Mark bot={props.bot} />
              {titled(props.bot)}
            </Logo>
          </header>
          <SidebarSection>
            <For each={places()}>
              {(one) => (
                <SidebarLink
                  href={one.href}
                  icon={<Icon icon={one.icon} />}
                  current={place() === one.href}
                >
                  {one.title}
                </SidebarLink>
              )}
            </For>
          </SidebarSection>
          <footer class="frame-foot">
            <Button variant="ghost" size="sm" onClick={props.onLeave}>
              Sign out
            </Button>
            <SchemeToggle />
          </footer>
        </Sidebar>
        <Main class="frame-main" tabindex="-1">
          <Topbar class="frame-bar">
            <Mark bot={props.bot} />
            <strong>{titled(props.bot)}</strong>
          </Topbar>
          <div>{props.children}</div>
        </Main>
        <TabBar>
          <For each={places().filter((one) => !one.isRare)}>
            {(one) => (
              <TabBarLink
                href={one.href}
                icon={<Icon icon={one.icon} />}
                current={place() === one.href}
              >
                {one.title}
              </TabBarLink>
            )}
          </For>
        </TabBar>
      </AppShell>
    </>
  );
}
