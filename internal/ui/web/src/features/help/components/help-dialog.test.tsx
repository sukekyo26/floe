import { renderToString } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { testBoot } from '@/components/test-boot';
import { setBoot, type Boot } from '@/config/boot';
import { HelpDialog } from '@/features/help/components/help-dialog';
import { IconsGot } from '@/features/help/components/help-icons';
import type { HelpRead } from '@/features/help/api/help';
import { createHelpLists } from '@/features/help/stores/help';
import type { Section } from '@/features/help/utils/sections';
import type { Screen } from '@/types/screen';

const READ: HelpRead = {
  templates: [
    { name: 'report', about: 'A page of sections', dir: '' },
    { name: 'memo', about: '', dir: '/t/templates/memo' },
  ],
  parts: [
    { name: 'html', about: 'HTML', dir: '' },
    { name: 'table', about: 'A table', dir: '', sample: true },
  ],
  themes: [{ name: 'ink', about: 'Ink on paper', dir: '' }],
  icons: [
    {
      set: 'lucide',
      title: 'lucide',
      about: 'Line icons',
      builtin: true,
      version: '1.72.0',
      count: 2052,
      absent: false,
      said: '',
    },
    { set: 'aws', title: 'AWS', about: 'AWS', builtin: false, version: '', count: 0, absent: true, said: '' },
  ],
  dirs: { templates: '/t/templates', parts: '/t/parts', themes: '/t/themes' },
};

const draw = (open: Section, screen: Screen = 'list', read: HelpRead | null = READ, failed = '') => {
  testBoot();
  const lists = createHelpLists({ readHelp: () => Promise.reject(new Error('unread')) });
  lists.state.set({ opened: 1, read, failed });
  return renderToString(
    <HelpDialog open={open} screen={screen} mac={false} onClosed={() => undefined} lists={lists} />,
  );
};
// shown tells whether the panel of section is the one not hidden
const shown = (html: string, section: Section) =>
  !String(new RegExp(`<div id="help-${section}"[^>]*>`).exec(html)?.[0]).includes('hidden=""');

describe(HelpDialog, () => {
  it('opens on the section asked for, its tab chosen', () => {
    expect.assertions(3);
    const html = draw('tasks', 'taskPage');
    expect([shown(html, 'tasks'), shown(html, 'pages')]).toStrictEqual([true, false]);
    expect(html).toMatch(/<button[^>]*role="tab"[^>]*aria-selected="true"[^>]*data-help="tasks"/);
    expect(html).toContain('ui_help_tasks_text');
  });

  it('lists the shortcuts of every screen, the screen’s first and marked', () => {
    expect.assertions(2);
    const html = draw('keys', 'frame');
    const groups = [...html.matchAll(/<section id="keys-(\w+)"[^>]*data-testid="keys-part"([^>]*)>/g)];
    expect(groups.map((g) => g[1])).toStrictEqual(['frame', 'list', 'tasks']);
    expect(groups.map((g) => String(g[2]).includes('data-now="true"'))).toStrictEqual([true, false, false]);
  });

  it('lists what the server read, the built-in and one’s own apart, saying so when there are none of one’s own', () => {
    expect.assertions(4);
    const html = draw('templates');
    expect(html).toMatch(/data-testid="help-builtin".*ui_help_builtin_list:1.*data-name="report".*A page of sections/s);
    expect(html).toMatch(/data-testid="help-own".*ui_help_own_list:1.*data-name="memo"/s);
    expect(draw('templates', 'list', { ...READ, templates: READ.templates.filter((e) => !e.dir) })).toMatch(
      /data-testid="help-own".*ui_help_own_list:0.*data-testid="help-own-none"/s,
    );
    expect(draw('floe')).toContain('floe <!-- -->0.0.0');
  });

  it('tells how many versions a page keeps, as the server does', () => {
    expect.assertions(2);
    expect(draw('page')).toContain('ui_help_versions_text:20');
    expect(draw('floe')).toContain('ui_help_can_versions_text:20');
  });

  it('says why the lists are not there, in a mistake’s box: one’s own mistakes at their place, floe’s failure as its own', () => {
    expect.assertions(3);
    const html = draw('templates', 'list', {
      ...READ,
      drawing: { mistakes: [{ file: 'parts/x/part.html', line: 2, column: 5, text: 'bad' }] },
    });
    expect(html).toMatch(
      /data-testid="own-mistakes"[^>]*>.*M10\.3 4\.2.*ui_help_lists_broken.*parts\/x\/part\.html:2:5: bad/s,
    );
    expect(draw('templates', 'list', { ...READ, drawing: { failure: 'stopped' } })).toMatch(
      /data-testid="own-mistakes"[^>]*>.*ui_own_read_failed.*stopped/s,
    );
    expect(draw('templates', 'list', null, 'ui_help_lists_failed:down')).toMatch(
      /<div class="[^"]*bg-danger-soft[^"]*"><svg[^>]*><path d="M10\.3 4\.2.*ui_help_lists_failed:down/s,
    );
  });

  it('tells the settings in the order of their list, not on the task list, and what a task’s URLs are for', () => {
    expect.assertions(5);
    const settings = draw('settings');
    expect([...settings.matchAll(/<dt>([^<:]*)/g)].map((m) => m[1])).toStrictEqual([
      'ui_settings_theme',
      'ui_wait_answers',
      'ui_task_mode',
    ]);
    expect(settings).toMatch(/ui_task_mode:.*ui_task_mode_about.*ui_task_mode_more/s);
    expect(settings).toMatch(/ui_settings_theme:.*ui_settings_theme_about.*ui_help_theme_text/s);
    const tasks = draw('tasks', 'taskList');
    expect(tasks).not.toContain('ui_task_mode');
    expect(tasks).toMatch(/ui_help_task_urls:.*ui_help_task_urls_text:10/s);
  });

  it('shows the samples of templates, themes and the parts with one, each with a link to it larger', () => {
    expect.assertions(4);
    expect(draw('templates')).toMatch(
      /data-name="report".*data-testid="sample-shot".*src="\/api\/templates\/report\/sample".*href="\/api\/templates\/report\/sample" target="_blank"/s,
    );
    expect(draw('themes')).toMatch(/data-name="ink".*data-testid="sample-shot".*src="\/api\/themes\/ink\/sample"/s);
    const parts = draw('parts');
    expect(parts).toMatch(
      /data-name="table".*data-testid="sample-shot".*src="\/api\/parts\/table\/sample".*href="\/api\/parts\/table\/sample"/s,
    );
    // html's card ends before any sample or link to it
    expect(parts).toMatch(/data-name="html"((?!sample-shot|sample-larger).)*?<\/li>/s);
  });

  it('lists the icon sets as the server holds them, a set not fetched in a note, and searches those it has', () => {
    expect.assertions(4);
    const html = draw('icons');
    expect(html).toMatch(/data-name="lucide".*ui_help_icons_builtin.*ui_help_icons_count:2,052/s);
    expect(html).toMatch(
      /data-name="aws".*?ui_help_icons_absent.*?data-testid="icons-absent" role="note"[^>]*>(?:(?!<b).)*?ui_help_icons_ask:AWS/s,
    );
    expect(html).toMatch(/<select id="help-icons-set"[^>]*><option value="lucide"[^>]*>lucide<\/option><\/select>/);
    expect(html).toContain('ui_help_icons_hint');
  });

  it('tells what a search came to: the icons, how many of how many, or the server’s words', () => {
    expect.assertions(4);
    const icon = { name: 'lucide/user', category: 'account', svg: 'data:image/svg+xml;base64,PHN2Zy8+' };
    const got = (search: Parameters<typeof IconsGot>[0]['got']) => renderToString(<IconsGot got={search} />);
    expect(got({ kind: 'found', found: { total: 1, icons: [icon] } })).toMatch(
      /ui_help_icons_found:1.*<img src="data:image\/svg\+xml;base64,PHN2Zy8\+" alt="" [^>]*>.*lucide\/user/s,
    );
    expect(got({ kind: 'found', found: { total: 61, icons: [icon] } })).toContain('ui_help_icons_more:61');
    expect(got({ kind: 'found', found: { total: 0, icons: [], none: 'no icon holds "zz"' } })).toMatch(
      /data-testid="icons-none"[^>]*>no icon holds &quot;zz&quot;/,
    );
    expect(got({ kind: 'failed', said: 'run floe icons fetch aws' })).toMatch(
      /data-testid="icons-failed"[^>]*>.*?run floe/s,
    );
  });

  it('tells how many icons found could not be read and why the first could not, of the icons it shows the rest', () => {
    expect.assertions(4);
    const icon = { name: 'gcp/cloud-run', category: 'a', svg: 'data:image/svg+xml;base64,PHN2Zy8+' };
    const said = 'cloud-sql.svg: cannot be read; run floe icons fetch gcp --force';
    setBoot({
      messages: { ui_help_icons_found: 'found %d', ui_help_icons_unread_failed: 'unread %[1]d: %[2]s' },
    } as unknown as Boot);
    try {
      const shown = renderToString(
        <IconsGot got={{ kind: 'found', found: { total: 3, icons: [icon], unread: 2, unreadSaid: said } }} />,
      );
      // All found are told: the ones not read are not of those left for more words to narrow
      expect(shown).toContain('found 3');
      expect(shown).toMatch(/data-testid="icons-unread"[^>]*>.*unread 2: cloud-sql\.svg: cannot be read/s);
      expect(shown).toContain('data-name="gcp/cloud-run"');
      expect(renderToString(<IconsGot got={{ kind: 'found', found: { total: 1, icons: [icon] } }} />)).not.toContain(
        'icons-unread',
      );
    } finally {
      testBoot();
    }
  });

  it('paints a logo with a colour in it, its SVG the mask, hidden as the picture is; one without stays a picture', () => {
    expect.assertions(2);
    const svg = 'data:image/svg+xml;base64,PHN2Zy8+';
    const html = renderToString(
      <IconsGot
        got={{
          kind: 'found',
          found: {
            total: 2,
            icons: [
              { name: 'simple-icons/datadog', category: '', svg, colour: '632CA6' },
              { name: 'simple-icons/plain', category: '', svg },
            ],
          },
        }}
      />,
    );
    expect(html).toMatch(
      /data-name="simple-icons\/datadog"[^>]*><span aria-hidden="true" data-brand="true" style="--brand:#632CA6;--mask:url\(&quot;data:image\/svg\+xml;base64,PHN2Zy8\+&quot;\)"/,
    );
    expect(html).toMatch(
      /data-name="simple-icons\/plain"[^>]*><img src="data:image\/svg\+xml;base64,PHN2Zy8\+" alt=""/,
    );
  });

  it('names f as the star it puts on or takes off, in every group of the shortcuts', () => {
    expect.assertions(2);
    expect(
      draw('keys')
        .match(/<kbd[^>]*>f<\/kbd>.*?(ui_keys_star|ui_view_favorites)/gs)
        ?.map((m) => m.endsWith('ui_keys_star')),
    ).toStrictEqual([true, true, true]);
    expect(draw('keys')).not.toContain('ui_view_favorites');
  });

  it('tells how to start, the sandbox, and what to do when something goes wrong', () => {
    expect.assertions(4);
    expect(draw('floe')).toMatch(
      /ui_help_floe_text.*data-testid="help-flow".*ui_help_start:.*ui_help_start_text.*ui_help_can:.*ui_help_other:.*ui_help_repo_text/s,
    );
    expect(draw('pages')).not.toMatch(
      /ui_help_menu|ui_help_search|ui_help_shelf|ui_help_row|ui_help_beside|ui_help_news/,
    );
    expect(draw('page')).toContain('ui_help_safe_text');
    expect(draw('trouble')).toMatch(
      /ui_help_trouble_data_text.*ui_help_trouble_own_text.*ui_help_trouble_missing_text.*ui_help_trouble_server_text/s,
    );
  });
});
