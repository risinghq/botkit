import { Button } from "@risinghq/ui/solid/button";
import { PasswordField } from "@risinghq/ui/solid/password-field";
import { createSignal, onSettled } from "solid-js";

import { signIn } from "./api.ts";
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
    const link = takeLink();
    if (link) void enter({ link });
  });

  return (
    <main class="alone">
      <form class="sign-in" onSubmit={submit}>
        <h1>Sign in to your bot</h1>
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
      </form>
    </main>
  );
}
