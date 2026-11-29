import type { ThemesRead } from '@/features/settings/api/themes';
import type { Mistake } from '@/types/kit';
import type { MessageKey } from '@/types/messages.gen';
import type { Page } from '@/types/page';

// The part of the settings shown: the list, the default theme, the task mode; a page's themes are theme alone
export type Panel = 'list' | 'theme' | 'mode';

const TITLES: Record<Panel, MessageKey> = { list: 'ui_settings', theme: 'ui_settings_theme', mode: 'ui_settings_mode' };

export interface SettingsView {
  title: MessageKey;
  back: boolean;
  list: boolean;
  // broken is the line said over the parts: why the settings could not be read, or that settings.json cannot be
  broken: string | null;
  themes: boolean;
  mode: boolean;
  // close is the close button's words: the list saves nothing, a part with its button that saves cancels
  close: MessageKey;
  // themeNow and modeNow are the list's values: '' while read, — when they cannot be
  themeNow: string;
  modeNow: MessageKey | '—' | '';
  // modeSaves tells the task mode can be saved: not before it is read, as saving would write what it does not know
  modeSaves: boolean;
}

// settingsView is what the settings show of panel
export function settingsView(
  panel: Panel,
  page: boolean,
  read: ThemesRead | null,
  failed: string,
  brokenWords: string,
): SettingsView {
  const broken = failed ? (panel === 'theme' ? null : failed) : panel === 'list' && read?.settings ? brokenWords : null;
  const unread = failed !== '' || read?.settings !== undefined;
  return {
    title: page ? 'ui_theme_page' : TITLES[panel],
    back: !page && panel !== 'list',
    list: panel === 'list',
    broken,
    themes: panel === 'theme',
    mode: panel === 'mode',
    close: panel === 'list' ? 'ui_close' : 'ui_cancel',
    themeNow: read === null ? (failed ? '—' : '') : unread ? '—' : read.default || 'default',
    modeNow: read === null ? (failed ? '—' : '') : unread ? '—' : read.taskMode ? 'ui_mode_on' : 'ui_mode_off',
    modeSaves: read !== null,
  };
}

// A card of a theme: the one that takes a page's theme off has no name, and its about in the sample's place
export interface Card {
  name: string;
  about: string;
  dir: string;
  now: boolean;
}

// The line over the cards: what the default or the page's theme is now, or why there are no cards
export type Now =
  | { kind: 'reading' }
  | { kind: 'failed'; why: string }
  | { kind: 'ownBroken' }
  | { kind: 'settingsBroken' }
  | { kind: 'now'; name: string }
  | { kind: 'gone'; name: string }
  | { kind: 'pageMore' }
  | { kind: 'pickedGone'; name: string };

export interface Cards {
  now: Now;
  cards: Card[];
  // checked is the card chosen as they are drawn; null for none
  checked: string | null;
  // mistakes are those that stop every drawing, in the cards' place
  mistakes: string[];
}

// toldAt is a mistake at its place as the CLI words it
export const toldAt = (m: Mistake): string =>
  (m.file ? `${[m.file, m.line, m.line && m.column].filter(Boolean).join(':')}: ` : '') + m.text;

// Marks are what the cards mark of an opening's read: the line over them, the theme now, the card checked
interface Marks {
  now: Now;
  nowName: string | null;
  checked: string | null;
}

// marksOf are the marks of read: unset is the first card's about, of a page's
function marksOf(read: ThemesRead, pageTheme: string | null): Marks {
  const there = (name: string) => read.themes.some((th) => th.name === name);
  if (pageTheme !== null) {
    const on = there(pageTheme);
    return {
      now: on ? { kind: 'pageMore' } : { kind: 'pickedGone', name: pageTheme },
      nowName: null,
      checked: on ? pageTheme : null,
    };
  }
  const shown = read.default || 'default';
  const settled = there(shown) && read.settings === undefined;
  const now: Now =
    read.settings !== undefined
      ? { kind: 'settingsBroken' }
      : settled
        ? { kind: 'now', name: shown }
        : { kind: 'gone', name: shown };
  // The default as it is, or the first card where it is none of them
  return { now, nowName: settled ? shown : null, checked: settled ? shown : (read.themes[0]?.name ?? null) };
}

// themeCards are the cards of the default's choice or of a page's: drawn of what is kept, so that they stay while read
// again; marked of this opening's read alone, so that the last opening's never shows, none marked until it comes
export function themeCards(
  kept: ThemesRead | null,
  read: ThemesRead | null,
  failed: string,
  pageTheme: string | null,
): Cards {
  if (failed) return { now: { kind: 'failed', why: failed }, cards: [], checked: null, mistakes: [] };
  if (!kept) return { now: { kind: 'reading' }, cards: [], checked: null, mistakes: [] };
  if (kept.drawing) {
    const mistakes = [...(kept.drawing.mistakes ?? []).map(toldAt), kept.drawing.failure ?? ''].filter(Boolean);
    return { now: { kind: 'ownBroken' }, cards: [], checked: null, mistakes };
  }
  const marks: Marks = read ? marksOf(read, pageTheme) : { now: { kind: 'reading' }, nowName: null, checked: null };
  return {
    now: marks.now,
    cards: kept.themes.map((th) => ({ name: th.name, about: th.about, dir: th.dir, now: th.name === marks.nowName })),
    checked: marks.checked,
    mistakes: [],
  };
}

// pageShown is the page whose themes the settings draw: the one opened for, from the first draw of the opening (the
// modal shows on it at once, so a way back drawn for a moment would take the focus), kept while it closes (target null)
export const pageShown = (shown: Page | null, target: { page: Page | null } | null): Page | null =>
  target ? target.page : shown;
