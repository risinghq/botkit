import { getBot } from "./api.ts";

const PAUSE = 1_500;

/** How long the bot may stay silent while it starts again. */
export const RESTART = 20_000;

export const pause = () => new Promise((resolve) => setTimeout(resolve, PAUSE));

/** Waits for a bot that starts again, and says whether it came back in time. */
export async function isBack() {
  const started = performance.now();

  while (performance.now() - started < RESTART) {
    await pause();

    const answers = await getBot().then(
      () => true,
      () => false,
    );

    if (answers) return true;
  }

  return false;
}
