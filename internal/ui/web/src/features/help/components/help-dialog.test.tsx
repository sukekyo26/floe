import { renderToString } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { testBoot } from '@/components/test-boot';
import { HelpDialog } from '@/features/help/components/help-dialog';
import type { HelpRead } from '@/features/help/api/help';
import { createHelpLists } from '@/features/help/stores/help';
import type { Section } from '@/features/help/utils/sections';
import type { Screen } from '@/types/screen';

const READ: HelpRead = {
  templates: [
    { name: 'report', about: 'A page of sections', dir: '' },
    { name: 'memo', about: '', dir: '/t/templates/memo' },
  ],
  parts: [],
  themes: [],
  dirs: { templates: '/t/templates', parts: '/t/parts', themes: '/t/themes' },
};

const draw = (open: Section, screen: Screen = 'list', read: HelpRead | null = READ) => {
  testBoot();
  const lists = createHelpLists({ readHelp: () => Promise.reject(new Error('unread')) });
  lists.state.set({ opened: 1, read, failed: '' });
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

  it('says why the lists are not there', () => {
    expect.assertions(1);
    const html = draw('templates', 'list', {
      ...READ,
      drawing: { mistakes: [{ file: 'parts/x/part.html', text: 'bad' }] },
    });
    expect(html).toMatch(/ui_help_lists_broken.*parts\/x\/part\.html: bad/s);
  });
});
