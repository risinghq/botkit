import { Button } from "@risinghq/ui/solid/button";
import { PasswordField } from "@risinghq/ui/solid/password-field";
import { Show, createSignal, onSettled } from "solid-js";

import { signIn } from "./api.ts";
import { brand } from "./brand.ts";
import { Mark } from "./Mark.tsx";
import { takeLink } from "./route.ts";
import { reason } from "./words.ts";
import "./SignIn.css";

export function SignIn(props: { onDone: () => void }) {
  const [password, setPassword] = createSignal("");
  const [error, setError] = createSignal("");
  const [isBusy, setBusy] = createSignal(false);

  const enter = async (proof: Parameters<typeof signIn>[0]) => {
    setBusy(true);
    setError("");

    try {
      await signIn(proof);
      props.onDone();
    } catch (failure) {
      setError(reason(failure));
    } finally {
      setBusy(false);
    }
  };

  const submit = (event: SubmitEvent) => {
    event.preventDefault();
    if (!isBusy()) void enter({ password: password() });
  };

  onSettled(() => {
    if (brand) document.title = `Sign in · ${brand.name}`;

    const follow = () => {
      const link = takeLink();
      if (link) void enter({ link });
    };

    follow();
    addEventListener("hashchange", follow);

    return () => removeEventListener("hashchange", follow);
  });

  return (
    <main class="entrance">
      <Show when={brand}>
        <div class="entrance-scene" />
      </Show>
      <form class="sign-in" onSubmit={submit}>
        <Show when={brand}>
          {(known) => <Mark bot={known().name} size="lg" />}
        </Show>
        <h1>Sign in to {brand?.name ?? "your bot"}</h1>
        <PasswordField
          label="Password"
          description="The person who set up the bot chose it. They can also send you a link that signs you in without it."
          autoComplete="current-password"
          error={error()}
          value={password()}
          onValueChange={setPassword}
        />
        <Button
          type="submit"
          variant="primary"
          aria-busy={isBusy() ? "true" : undefined}
        >
          Sign in
        </Button>
        <Show when={brand}>
          {(known) => <a href="/">What is {known().name}?</a>}
        </Show>
      </form>
    </main>
  );
}
