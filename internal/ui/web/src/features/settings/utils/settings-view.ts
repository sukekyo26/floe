import type { ThemesRead } from '@/features/settings/api/themes';
import type { Drawing } from '@/types/kit';
import type { MessageKey } from '@/types/messages.gen';
import type { Page } from '@/types/page';

// The part of the settings shown: the list, the default theme, the task mode, the way answers are waited for; a page's
// themes are theme alone
export type Panel = 'list' | 'theme' | 'mode' | 'answers';

const TITLES: Record<Panel, MessageKey> = {
  list: 'ui_settings',
  theme: 'ui_settings_theme',
  mode: 'ui_task_mode',
  answers: 'ui_wait_answers',
};

export interface SettingsView {
  title: MessageKey;
  back: boolean;
  list: boolean;
  // broken is the line said over the parts: why the settings could not be read, or that settings.json cannot be
  broken: string | null;
  themes: boolean;
  mode: boolean;
  answers: boolean;
  // close is the close button's words: the list saves nothing, a part with its button that saves cancels
  close: MessageKey;
  // themeNow, modeNow and answersNow are the list's values: '' while read, — when they cannot be
  themeNow: string;
  modeNow: MessageKey | '—' | '';
  answersNow: MessageKey | '—' | '';
  // modeSaves tells the task mode, or the way answers are waited for, can be saved: not before it is read, as saving
  // would write what it does not know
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
    answers: panel === 'answers',
    close: panel === 'list' ? 'ui_close' : 'ui_cancel',
    themeNow: read === null ? (failed ? '—' : '') : unread ? '—' : read.default || 'default',
    modeNow: read === null ? (failed ? '—' : '') : unread ? '—' : read.taskMode ? 'ui_mode_on' : 'ui_mode_off',
    answersNow:
      read === null
        ? failed
          ? '—'
          : ''
        : unread
          ? '—'
          : read.waitAnswers
            ? 'ui_wait_answers_wait'
            : 'ui_wait_answers_tell',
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
  | { kind: 'ownBroken'; drawing: Drawing }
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
}

// themeCards are the cards of the default's choice or of a page's: unset is the first card's about, of a page's
export function themeCards(read: ThemesRead | null, failed: string, pageTheme: string | null): Cards {
  if (failed) return { now: { kind: 'failed', why: failed }, cards: [], checked: null };
  if (!read) return { now: { kind: 'reading' }, cards: [], checked: null };
  if (read.drawing) return { now: { kind: 'ownBroken', drawing: read.drawing }, cards: [], checked: null };
  const cards = (now: (name: string) => boolean) =>
    read.themes.map((th) => ({ name: th.name, about: th.about, dir: th.dir, now: now(th.name) }));
  if (pageTheme !== null) {
    const there = read.themes.some((th) => th.name === pageTheme);
    return {
      now: there ? { kind: 'pageMore' } : { kind: 'pickedGone', name: pageTheme },
      cards: cards(() => false),
      checked: there ? pageTheme : null,
    };
  }
  const shown = read.default || 'default';
  const there = read.themes.some((th) => th.name === shown);
  const now: Now =
    read.settings !== undefined
      ? { kind: 'settingsBroken' }
      : there
        ? { kind: 'now', name: shown }
        : { kind: 'gone', name: shown };
  const drawn = cards((name) => name === shown && there && read.settings === undefined);
  // The default as it is, or the first card where it is none of them
  return { now, cards: drawn, checked: drawn.find((c) => c.now)?.name ?? drawn[0]?.name ?? null };
}

// pageShown is the page whose themes the settings draw: the one opened for, from the first draw of the opening (the
// modal shows on it at once, so a way back drawn for a moment would take the focus), kept while it closes (target null)
export const pageShown = (shown: Page | null, target: { page: Page | null } | null): Page | null =>
  target ? target.page : shown;
