import { renderToString } from 'react-dom/server';
import { describe, expect, it, onTestFinished, vi } from 'vitest';

import { FrameRoute } from '@/app/routes/frame';
import { testBoot } from '@/components/test-boot';
import { getBoot, setBoot } from '@/config/boot';
import { answers, type Question } from '@/features/answers/stores/answers';
import { pages } from '@/stores/pages';
import type { Page } from '@/types/page';

const page: Page = {
  slug: 'p',
  title: 'Notes',
  description: '',
  createdAt: '',
  updatedAt: '',
  taskProject: '',
  versionCount: 2,
};

// The frame of p, at search, as the list read has it (entries), with what the tab kept (sessionStorage)
function draw(search: string, entries: Page[] = [page], kept: Record<string, string> = {}, version = '') {
  testBoot();
  setBoot({ ...getBoot(), screen: 'frame', framed: 'p', version });
  const held = new Map(Object.entries(kept));
  vi.stubGlobal('window', {
    location: {
      host: '127.0.0.1:7325',
      origin: 'http://127.0.0.1:7325',
      hash: '',
      search,
      href: `http://127.0.0.1:7325/a/p/${search}`,
    },
    sessionStorage: {
      getItem: (key: string) => held.get(key) ?? null,
      setItem: () => undefined,
      removeItem: () => undefined,
    },
  });
  pages.state.set({ ...pages.state.get(), read: true, entries });
  return renderToString(<FrameRoute />);
}

const shown = (html: string, id: string) => new RegExp(`id="${id}"(?![^>]*hidden="")`).test(html);

describe(FrameRoute, () => {
  it('shows the page found, and not the words of none found, its search or the diff', () => {
    expect.assertions(4);
    const html = draw('');
    expect(shown(html, 'frame')).toBe(true);
    expect(shown(html, 'notfound')).toBe(false);
    expect(shown(html, 'search')).toBe(false);
    expect(shown(html, 'diff')).toBe(false);
  });

  it('shows the words of a page not found with the list’s search to look for it, and no page', () => {
    expect.assertions(3);
    const html = draw('', []);
    expect(shown(html, 'notfound')).toBe(true);
    expect(shown(html, 'search')).toBe(true);
    expect(shown(html, 'frame')).toBe(false);
  });

  it('shows the diff in a diff, and neither the page, loading nothing, nor its tags', () => {
    expect.assertions(3);
    const html = draw('?diff');
    expect(shown(html, 'diff')).toBe(true);
    expect(html).toMatch(/<iframe id="frame"(?![^>]*src=)[^>]*hidden=""/);
    expect(shown(html, 'frame-tags')).toBe(false);
  });

  it('opened from a task’s page, goes back to it by its back link', () => {
    expect.assertions(4);
    const back = '/tasks?project=x&task=%23128';
    const html = draw('', [page], { 'pages.order': JSON.stringify({ order: ['p'], shown: ['p'], back }) });
    expect(html).toMatch(
      /<a id="back" href="\/tasks\?project=x&amp;task=%23128"[^>]*>.*#128<\/span><\/a><nav id="screens"/s,
    );
    // Shown on any screen: no link of the header goes to a task's page
    expect(html).toMatch(/<a id="back"[^>]*class="inline-flex /);
    expect(html).toMatch(/<a id="to-tasks"[^>]*aria-current="page"/);
    expect(html).not.toMatch(/<a id="to-list"[^>]*aria-current/);
  });

  it('opened from the page list, goes back to it by the header’s Pages, its back link there hidden till 56rem', () => {
    expect.assertions(3);
    const html = draw('', [page], {
      'pages.order': JSON.stringify({ order: ['p'], shown: ['p'], back: '/?view=fav' }),
    });
    expect(html).toMatch(/<a id="to-list" href="\/\?view=fav"/);
    expect(html).toMatch(/<a id="to-list"[^>]*aria-current="page"/);
    expect(html).toMatch(/<a id="back" href="\/\?view=fav"[^>]*class="hidden mid:inline-flex /);
  });

  it('opened from the task list, goes back to it by the header’s Task list, its back link there hidden till 56rem', () => {
    expect.assertions(3);
    const html = draw('', [page], {
      'pages.order': JSON.stringify({ order: ['p'], shown: ['p'], back: '/tasks?project=x' }),
    });
    expect(html).toMatch(/<a id="to-tasks" href="\/tasks\?project=x"/);
    expect(html).toMatch(/<a id="to-tasks"[^>]*aria-current="page"/);
    expect(html).toMatch(/<a id="back" href="\/tasks\?project=x"[^>]*class="hidden mid:inline-flex /);
  });

  it('goes back to the list as the tab last had it by its logo and by the words of a page not found', () => {
    expect.assertions(2);
    const html = draw('', [], { 'pages.list': '?tag=a' });
    expect(html).toMatch(/data-testid="brand"[^>]*href="\/\?tag=a"|href="\/\?tag=a"[^>]*data-testid="brand"/);
    expect(html).toMatch(/id="notfound-back"[^>]*href="\/\?tag=a"|href="\/\?tag=a"[^>]*id="notfound-back"/);
  });

  it('leads the answers of an older version to the latest', () => {
    expect.assertions(1);
    const question: Question = {
      id: 'q',
      number: 1,
      question: 'Q',
      options: [],
      many: false,
      recommend: '',
      shown: { question: 'Q', options: [] },
      answer: null,
    };
    const before = answers.state.get();
    onTestFinished(() => {
      answers.state.set(before);
    });
    answers.state.set({ ...before, slug: 'p', page: { version: 1, confirmed: false, questions: [question] } });
    const html = draw('', [page], {}, '2');
    expect(html).toMatch(/<a id="answers-show" href="\/a\/p\/"/);
  });

  it('prints the whole URL of the page alone where the page is printed', () => {
    expect.assertions(1);
    expect(draw('')).toMatch(
      /<a id="print-raw"[^>]*href="http:\/\/127\.0\.0\.1:7325\/a\/p\/\?raw"[^>]*>http:\/\/127\.0\.0\.1:7325\/a\/p\/\?raw<\/a>/,
    );
  });
});
