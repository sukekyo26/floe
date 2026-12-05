import { renderToString } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { testBoot } from '@/components/test-boot';
import type { ThemesRead } from '@/features/settings/api/themes';
import { SettingsDialog } from '@/features/settings/components/settings-dialog';
import type { ThemeWrites } from '@/features/settings/stores/choose-theme';
import type { Settings, SettingsState } from '@/features/settings/stores/settings';
import { createStore } from '@/lib/store';
import type { Page } from '@/types/page';

const read: ThemesRead = {
  themes: [
    { name: 'default', about: 'Plain', dir: '' },
    { name: 'mine', about: '', dir: '/t/mine' },
  ],
  default: 'mine',
  taskMode: true,
  waitAnswers: false,
};
const draw = (state: Partial<SettingsState>, page: Page | null) => {
  testBoot();
  const settings = {
    state: createStore<SettingsState>({ opened: 1, read, failed: '', ...state }),
    open: () => Promise.resolve(),
    saved: () => undefined,
  } as Settings;
  return renderToString(
    <SettingsDialog
      target={{ page, back: null }}
      onClosed={() => undefined}
      settings={settings}
      writes={{} as ThemeWrites}
    />,
  );
};
const attrs = (html: string, start: string) => String(new RegExp(`${start}[^>]*>`).exec(html)?.[0]);
// radios are the theme cards' radios, as value: checked
const radios = (html: string) =>
  [...html.matchAll(/<input type="radio"[^>]*>/g)].map(
    (m) => `${String(/value="([^"]*)"/.exec(m[0])?.[1])}:${String(m[0].includes('checked=""'))}`,
  );

describe(SettingsDialog, () => {
  it('opens on its list in its groups, with the values read and its part told, the theme chosen checked', () => {
    expect.assertions(5);
    const html = draw({}, null);
    expect(attrs(html, '<dialog')).toMatch(/data-panel="list"[^>]*w-\[min\(40rem/);
    // The head's two marks, by name on the svg itself, the page's hidden
    expect(
      [...html.matchAll(/<svg data-testid="([^"]*)"([^>]*)>/g)].map(
        (m) => `${String(m[1])}:${String(m[2]?.includes('hidden=""'))}`,
      ),
    ).toStrictEqual(['page-icon:true', 'settings-icon:false']);
    // Its parts in three groups, each under its heading
    expect(
      [...html.matchAll(/<section[^>]*><h3[^>]*>([^<]*)<\/h3>(.*?)<\/section>/gs)].map(
        (m) =>
          `${String(m[1])}:${[...String(m[2]).matchAll(/data-panel="([^"]*)"/g)].map((p) => String(p[1])).join(',')}`,
      ),
    ).toStrictEqual([
      'ui_settings_group_theme:undefined:theme',
      'ui_settings_group_page:undefined:answers',
      'ui_settings_group_task:undefined:mode',
    ]);
    expect(html).toMatch(
      /id="settings-theme-now"[^>]*>mine<.*id="settings-answers-now"[^>]*>ui_wait_answers_tell.*id="settings-mode-now"[^>]*>ui_mode_on/s,
    );
    expect(radios(html)).toStrictEqual(['default:false', 'mine:true']);
  });

  it('says one’s own mistakes once, in a box in the cards’ place, and the themes’ failure in a box of its own', () => {
    expect.assertions(4);
    const page = { slug: 'a', title: 'A', theme: 'mine' } as Page;
    const broken = draw(
      { read: { ...read, drawing: { mistakes: [{ file: 'p.html', line: 3, column: 2, text: 'bad' }] } } },
      page,
    );
    expect(broken).toMatch(/data-testid="own-mistakes"[^>]*>.*M10\.3 4\.2.*ui_theme_own_broken.*p\.html:3:2: bad/s);
    expect(broken.match(/ui_theme_own_broken/g)).toHaveLength(1);
    expect(attrs(broken, '<div id="theme-grid"')).toContain('hidden=""');
    expect(draw({ read: null, failed: 'ui_theme_load_failed:down' }, page)).toMatch(
      /id="theme-now"[^>]*hidden="".*M10\.3 4\.2.*ui_theme_load_failed:down/s,
    );
  });

  it('opens a page’s themes alone, wide, the page’s theme checked and no card that takes it off', () => {
    expect.assertions(2);
    const html = draw({}, { slug: 'a', title: 'A', theme: 'mine' } as Page);
    expect(attrs(html, '<dialog')).toMatch(/data-panel="theme"[^>]*w-\[min\(64rem/);
    expect(radios(html)).toStrictEqual(['default:false', 'mine:true']);
  });

  it('gives each theme card a link to its sample larger, outside the label, so that it picks nothing', () => {
    expect.assertions(3);
    const html = draw({}, { slug: 'a', title: 'A', theme: 'mine' } as Page);
    const labels = [...html.matchAll(/<label[^>]*>(.*?)<\/label>(<span[^>]*><a [^>]*>)?/gs)].filter((m) =>
      m[1]?.includes('type="radio"'),
    );
    expect(labels.map((m) => String(m[1]?.includes('<a '))).join(' ')).toBe('false false');
    expect(labels.map((m) => String(/href="([^"]*)" target="_blank"/.exec(String(m[2]))?.[1]))).toStrictEqual([
      '/api/themes/default/sample',
      '/api/themes/mine/sample',
    ]);
    // Each link named by its theme, as a dozen of them stand in one list
    expect(labels.map((m) => String(/aria-label="([^"]*)"/.exec(String(m[2]))?.[1]))).toStrictEqual([
      'ui_help_larger_of:default',
      'ui_help_larger_of:mine',
    ]);
  });

  it('draws a page’s themes from its opening: no way back to take the focus', () => {
    expect.assertions(3);
    const html = draw({}, { slug: 'a', title: 'A' } as Page);
    expect(attrs(html, '<button type="button" id="settings-back"')).toContain('hidden=""');
    expect(html).toMatch(/id="settings-title"[^>]*>ui_theme_page:/);
    expect(attrs(html, '<svg data-testid="page-icon"')).not.toContain('hidden=""');
  });
});
