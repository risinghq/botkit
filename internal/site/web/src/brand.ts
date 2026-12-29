const written = document.querySelector<HTMLMetaElement>("meta[name=bot]");

/**
 * The name and the mark of a bot with a look of its own. The server writes them
 * in the page, so the sign-in has them too.
 */
export const brand = written && {
  name: written.content,
  mark: written.dataset.mark,
};
