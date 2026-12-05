import type { Client } from '@/lib/api-client';
import { t } from '@/lib/t';
import type { Drawing, KitEntry } from '@/types/kit';
import type { MessageKey } from '@/types/messages.gen';
import { PAGES_API } from '@/utils/page-urls';

export type Theme = KitEntry;

// ThemesRead is GET /api/themes: the themes, the default chosen, the task mode and whether agents wait for answers;
// settings is why settings.json could not be read, drawing what keeps every page from being drawn
export interface ThemesRead {
  themes: Theme[];
  default: string;
  taskMode: boolean;
  waitAnswers: boolean;
  // settings is the report of why settings.json could not be read (the server's usererr.Report)
  settings?: object;
  drawing?: Drawing;
}

const json = (body: unknown): RequestInit => ({
  method: 'PUT',
  headers: { 'content-type': 'application/json' },
  body: JSON.stringify(body),
});
// pageThemeWords are the words of a page's theme refused: changed meanwhile (409), or not drawn in it, its look kept
// (400: the theme, one's own things or the data); null for any other answer, said as the server words it
export const pageThemeWords = (status: number): MessageKey | null =>
  status === 409 ? 'ui_theme_page_changed' : status === 400 ? 'ui_theme_page_undrawn' : null;

const reason = async (res: Response) => (res.ok ? '' : t('ui_http_error', await res.text(), res.status));

// readThemes reads the themes, throwing what keeps them from being read
export async function readThemes(client: Client): Promise<ThemesRead> {
  const res = await client.api('/api/themes');
  if (!res.ok) throw new Error(t('ui_http_error', await res.text(), res.status));
  return (await res.json()) as ThemesRead;
}

// A change of one setting, the others as they are
export type SettingChange = { theme: string } | { taskMode: boolean } | { waitAnswers: boolean };

// putSettings writes one setting alone: '' or the reason
export async function putSettings(client: Client, body: SettingChange): Promise<string> {
  try {
    return await reason(await client.api('/api/settings', json(body)));
  } catch (err) {
    return err instanceof Error ? err.message : String(err);
  }
}

// putPageTheme writes a page's theme: '' or the reason, a page changed meanwhile (409) or not drawn
// in it (400) said as such, as the server's words are of the command line
export async function putPageTheme(client: Client, slug: string, theme: string): Promise<string> {
  try {
    const res = await client.api(`${PAGES_API}/${encodeURIComponent(slug)}/theme`, json({ theme }));
    const words = pageThemeWords(res.status);
    return words ? t(words) : await reason(res);
  } catch (err) {
    return err instanceof Error ? err.message : String(err);
  }
}
