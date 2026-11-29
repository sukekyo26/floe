// freeOf tells no modal open in opened, the ids of those open, but closing: the one closed in the same press, which is
// still open till React draws (the search, as its foot's menu opens the settings)
export const freeOf = (opened: readonly string[], closing = ''): boolean => opened.every((id) => id === closing);

// freeToOpen tells no modal open, which the search, the settings, the help and a category's Add a page wait for, and
// a page's keys
export const freeToOpen = (closing = ''): boolean =>
  freeOf(
    [...document.querySelectorAll('dialog[open]')].map((d) => d.id),
    closing,
  );
