import {
  putPageTheme as putPageThemeOf,
  putSettings as putSettingsOf,
  type SettingChange,
} from '@/features/settings/api/themes';
import { client } from '@/lib/api-client';
import { t } from '@/lib/t';
import { pages as pagePages, type Pages } from '@/stores/pages';
import { toasts as pageToasts, type Toasts } from '@/stores/toasts';
import type { Page } from '@/types/page';

type WhileHeld = (write: () => Promise<void>) => Promise<boolean>;

// What came of a write: ran is false for a second press while held, which leaves the modal as it is
export interface Written {
  ran: boolean;
  why: string;
}

export interface ThemeWrites {
  // chooseTheme writes the default theme, or a page's (page): a page's is said and the list read, held, before the
  // caller closes the modal; the default's is told to the settings (saved) and said, the modal left open on its list
  chooseTheme: (call: {
    page: Page | null;
    theme: string;
    whileHeld: WhileHeld;
    saved: () => void;
  }) => Promise<Written>;
  // saveTaskMode writes the task mode alone, saveWaitAnswers whether agents wait for answers alone, the others as they are
  saveTaskMode: (call: { on: boolean; whileHeld: WhileHeld; saved: () => void }) => Promise<Written>;
  saveWaitAnswers: (call: { on: boolean; whileHeld: WhileHeld; saved: () => void }) => Promise<Written>;
}

interface Deps {
  putSettings?: (body: SettingChange) => Promise<string>;
  putPageTheme?: (slug: string, theme: string) => Promise<string>;
  toasts?: Toasts;
  pages?: Pages;
}

// A refusal is said in a toast, in the modal (useMovedOverlay), which stays open to try again
export function createThemeWrites({
  putSettings = (body) => putSettingsOf(client, body),
  putPageTheme = (slug, theme) => putPageThemeOf(client, slug, theme),
  toasts = pageToasts,
  pages = pagePages,
}: Deps = {}): ThemeWrites {
  // saveSetting writes change, saying it in a toast, set, or its refusal, failed with the reason
  const saveSetting = async (
    change: SettingChange,
    { whileHeld, saved }: { whileHeld: WhileHeld; saved: () => void },
    set: string,
    failed: (why: string) => string,
  ): Promise<Written> => {
    let why = '';
    const ran = await whileHeld(async () => {
      why = await putSettings(change);
    });
    if (!ran) return { ran, why };
    if (why) toasts.toast(failed(why), { tone: 'mistake' });
    else {
      saved();
      toasts.toast(set);
    }
    return { ran, why };
  };
  return {
    chooseTheme: async ({ page, theme, whileHeld, saved }) => {
      let why = '';
      const ran = await whileHeld(async () => {
        why = page ? await putPageTheme(page.slug, theme) : await putSettings({ theme });
        if (why || !page) return;
        toasts.toast(t('ui_theme_page_set', theme));
        await pages.load();
      });
      if (!ran) return { ran, why };
      if (why) toasts.toast(t(page ? 'ui_theme_page_failed' : 'ui_theme_set_failed', why), { tone: 'mistake' });
      else if (!page) {
        saved();
        toasts.toast(t('ui_theme_set', theme));
      }
      return { ran, why };
    },
    saveTaskMode: ({ on, ...call }) =>
      saveSetting({ taskMode: on }, call, t(on ? 'ui_task_mode_set_on' : 'ui_task_mode_set_off'), (why) =>
        t('ui_task_mode_failed', why),
      ),
    saveWaitAnswers: ({ on, ...call }) =>
      saveSetting(
        { waitAnswers: on },
        call,
        t('ui_wait_answers_set', t(on ? 'ui_wait_answers_wait' : 'ui_wait_answers_tell')),
        (why) => t('ui_wait_answers_failed', why),
      ),
  };
}

export const themeWrites = createThemeWrites();
