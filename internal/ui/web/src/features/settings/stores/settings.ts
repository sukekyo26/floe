import { readThemes as readThemesOf, type ThemesRead } from '@/features/settings/api/themes';
import { client } from '@/lib/api-client';
import { createKeptRead, type KeptRead, type KeptState } from '@/lib/kept-read';
import { t } from '@/lib/t';

// The settings, read each opening: the theme cards are drawn of what is kept, what they mark (the theme now, the
// card checked, the task mode) of this opening's read alone
export type SettingsState = KeptState<ThemesRead>;

export interface Settings extends KeptRead<ThemesRead> {
  // saved is the default theme or the task mode written: the settings read and kept hold it, settings.json readable again
  saved: (change: { default: string } | { taskMode: boolean }) => void;
}

interface Deps {
  readThemes?: () => Promise<ThemesRead>;
}

export function createSettings({ readThemes = () => readThemesOf(client) }: Deps = {}): Settings {
  const kept = createKeptRead(readThemes, (why) => t('ui_theme_load_failed', why));
  return {
    ...kept,
    saved: (change) => {
      const now = kept.state.get();
      if (!now.read) return;
      const { settings: _gone, ...read } = now.read;
      const next = { ...read, ...change };
      kept.state.set({ ...now, read: next, kept: next });
    },
  };
}

export const settings = createSettings();
