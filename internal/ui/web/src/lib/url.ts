// This tab's URL: read, written in place, and left for another; its keys are read by utils/page-urls.ts

// here is this tab's URL as it stands now, to read, never to keep or move by
export const here = (): Readonly<Pick<Location, 'href' | 'host' | 'origin' | 'pathname' | 'search' | 'hash'>> =>
  window.location;

// replaceHere writes href as this tab's URL, adding no history and keeping its state
export const replaceHere = (href: string): void => {
  window.history.replaceState(window.history.state, '', href);
};

// go leaves this page for href, as a link pressed would
export const go = (href: string): void => {
  window.location.assign(href);
};

// goInstead leaves this page for href in its place in the history, so that the way back does not come to it
export const goInstead = (href: string): void => {
  window.location.replace(href);
};

// reload loads this page again
export const reload = (): void => {
  window.location.reload();
};
