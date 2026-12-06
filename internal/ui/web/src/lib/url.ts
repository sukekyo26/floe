// This tab's URL is read and written in place here alone; its keys are read by utils/page-urls.ts

// here is this tab's URL as it stands now, to read, never to keep or move by
export const here = (): Readonly<Pick<Location, 'href' | 'origin' | 'host' | 'pathname' | 'search' | 'hash'>> =>
  window.location;

// replaceHere writes href as this tab's URL, adding no history and keeping its state
export const replaceHere = (href: string): void => {
  window.history.replaceState(window.history.state, '', href);
};
