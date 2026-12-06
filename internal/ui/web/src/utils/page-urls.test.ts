import { describe, expect, it } from 'vitest';

import type { State } from '@/types/task';
import type { ListState } from '@/utils/list-view';
import {
  backOf,
  diffHref,
  downloadHref,
  frameQueryOf,
  isScreenHref,
  listHref,
  listQueryOf,
  listSearchHref,
  listSearchOf,
  openOf,
  pageHref,
  pairOf,
  picksSearch,
  projectTasksHref,
  rawHref,
  screenOf,
  tasksHref,
  withSearch,
  taskHref,
  taskOf,
  withoutVersion,
} from '@/utils/page-urls';

describe(pageHref, () => {
  it("writes a page's URLs", () => {
    expect.assertions(5);
    expect([
      pageHref({ slug: 'a' }),
      pageHref({ slug: 'a', v: 2 }),
      pageHref({ slug: 'a', file: 'x y.html' }),
    ]).toStrictEqual(['/a/a/', '/a/a/?v=2', '/a/a/?file=x%20y.html']);
    expect([
      rawHref({ slug: 'a' }),
      rawHref({ slug: 'a', v: 2, from: 1, key: 'k&' }),
      rawHref({ slug: 'a', file: 'd/x y.html' }),
    ]).toStrictEqual(['/a/a/?raw', '/a/a/?raw&v=2&from=1&key=k%26', '/a/a/d/x%20y.html']);
    expect([diffHref('a'), diffHref('a', 1, 3)]).toStrictEqual(['/a/a/?diff', '/a/a/?diff&from=1&to=3']);
    expect(downloadHref({ slug: 'a', v: 2 })).toBe('/api/pages/a/download?v=2');
    expect(taskHref({ project: 'p/q', name: 'S 1' })).toBe('/tasks?project=p%2Fq&task=S+1');
  });
});

const STATES = [
  { name: 'todo', new: true, first: false },
  { name: 'doing', new: false, first: true },
] as State[];
const LIST = { screen: 'list', states: STATES } as const;
const TASKS = { screen: 'tasks', states: STATES } as const;
const NONE: ListState = { view: 'all', kind: '', template: '', project: '', tag: '', q: '' };

describe(screenOf, () => {
  it("tells a task's page by a task named, and the list and a page whole by the server's screen", () => {
    expect.assertions(2);
    expect([
      screenOf({ screen: 'tasks' }, '?project=floe'),
      screenOf({ screen: 'tasks' }, '?project=floe&task=S1'),
      screenOf({ screen: 'tasks' }, '?project=floe&task='),
      screenOf({ screen: 'list' }, '?task=S1'),
      screenOf({ screen: 'frame' }, '?task=S1'),
    ]).toStrictEqual(['taskList', 'taskPage', 'taskList', 'list', 'frame']);
    // The way back reads task= as the screen does
    expect(
      ['?project=floe', '?project=floe&task=S1', '?project=floe&task='].map((q) => backOf(`/tasks${q}`, 'http://x').to),
    ).toStrictEqual(['tasks', 'task', 'tasks']);
  });
});

describe(taskOf, () => {
  it("reads back the task a task's URL is written with", () => {
    expect.assertions(1);
    const names = ['S1', 'S 1', '#130', 'a/b', 'a&b=c', '1', 'true'];
    expect(names.map((name) => taskOf(new URL(taskHref({ project: 'p', name }), 'http://x').search))).toStrictEqual(
      names,
    );
  });
});

describe(listQueryOf, () => {
  it('reads back each key of a list as it is written, on the page list and the task list', () => {
    expect.assertions(2);
    const pages: Partial<ListState>[] = [
      {},
      { view: 'new' },
      { view: 'fav' },
      { view: 'archived' },
      { kind: 'page' },
      { kind: 'link' },
      { kind: 'folder' },
      { template: 'tech-spec' },
      { project: 'p/q' },
      { tag: 'a b' },
      { q: 'x&y=z' },
      { view: 'fav', kind: 'folder', template: 't', project: 'p', tag: 'g', q: '1' },
    ];
    const read = (boot: typeof LIST | typeof TASKS, state: ListState) => {
      const { open: _open, ...back } = listQueryOf(listSearchOf(state, boot), boot);
      return back;
    };
    expect(pages.map((x) => read(LIST, { ...NONE, ...x }))).toStrictEqual(pages.map((x) => ({ ...NONE, ...x })));
    const tasks: Partial<ListState>[] = [{}, { view: 'todo' }, { project: 'p' }, { view: 'todo', project: 'p q' }];
    const first = { ...NONE, view: 'doing' };
    expect(tasks.map((x) => read(TASKS, { ...first, ...x }))).toStrictEqual(tasks.map((x) => ({ ...first, ...x })));
  });

  it('leaves the defaults out, and reads what is none of the views or kinds as the default', () => {
    expect.assertions(3);
    expect([
      listSearchOf(NONE, LIST),
      listSearchOf({ ...NONE, view: 'doing' }, TASKS),
      listSearchOf({ ...NONE, q: ' a ' }, LIST),
    ]).toStrictEqual(['', '', '?q=a']);
    expect(listQueryOf('?view=doing&kind=x', LIST)).toMatchObject({ view: 'all', kind: '' });
    expect(listQueryOf('?view=fav&kind=folder&template=t&tag=g&q=a&project=p', TASKS)).toMatchObject({
      view: 'doing',
      kind: '',
      template: '',
      tag: '',
      q: '',
      project: 'p',
    });
  });
});

describe(openOf, () => {
  it('reads every folder open= names', () => {
    expect.assertions(1);
    expect(openOf('?kind=folder&open=a&open=b%3Ad%2Fe')).toStrictEqual(['a', 'b:d/e']);
  });
});

// Each screen's URL from a query kept: the page list's and the task list's
const KEPT: readonly (readonly [string, string, string])[] = [
  ['', '/', '/tasks'],
  ['?', '/?', '/tasks?'],
  ['?&', '/?&', '/tasks?&'],
  ['?view=new', '/?view=new', '/tasks?view=new'],
  ['?view=fav&kind=folder&q=a+b', '/?view=fav&kind=folder&q=a+b', '/tasks?view=fav&kind=folder&q=a+b'],
  ['?x=1&view=archived', '/?x=1&view=archived', '/tasks?x=1&view=archived'],
  ['?q=%E3%81%82', '/?q=%E3%81%82', '/tasks?q=%E3%81%82'],
  ['?project=p%2Fq&tag=', '/?project=p%2Fq&tag=', '/tasks?project=p%2Fq&tag='],
];

// Each project's task list, at its first view and at todo
const PROJECTS: readonly (readonly [string, string, string])[] = [
  ['p', '/tasks?project=p', '/tasks?project=p&view=todo'],
  ['p/q', '/tasks?project=p%2Fq', '/tasks?project=p%2Fq&view=todo'],
  ['', '/tasks?project=', '/tasks?project=&view=todo'],
  ['a b', '/tasks?project=a+b', '/tasks?project=a+b&view=todo'],
  ['日本', '/tasks?project=%E6%97%A5%E6%9C%AC', '/tasks?project=%E6%97%A5%E6%9C%AC&view=todo'],
  ['&#=+%', '/tasks?project=%26%23%3D%2B%25', '/tasks?project=%26%23%3D%2B%25&view=todo'],
  ["!~'()", '/tasks?project=%21%7E%27%28%29', '/tasks?project=%21%7E%27%28%29&view=todo'],
];

// A page whole's search for words: the list's URL, the search read from it, and the URL the list writes as it opens
const SEARCHED: readonly (readonly [string, string, string, string])[] = [
  ['a b', '/?q=a+b', 'a b', '?q=a+b'],
  ['a+b', '/?q=a%2Bb', 'a+b', '?q=a%2Bb'],
  ['100%', '/?q=100%25', '100%', '?q=100%25'],
  ['a&b', '/?q=a%26b', 'a&b', '?q=a%26b'],
  ['#1', '/?q=%231', '#1', '?q=%231'],
  ['あいう', '/?q=%E3%81%82%E3%81%84%E3%81%86', 'あいう', '?q=%E3%81%82%E3%81%84%E3%81%86'],
  ["!~'()", '/?q=%21%7E%27%28%29', "!~'()", '?q=%21%7E%27%28%29'],
  ['  a  ', '/?q=a', 'a', '?q=a'],
  ['', '/', '', ''],
];

describe(listHref, () => {
  it('writes the screens’ URLs from a query kept, and a project’s task list', () => {
    expect.assertions(4);
    expect(KEPT.map(([x]) => listHref(x))).toStrictEqual(KEPT.map(([, list]) => list));
    expect(KEPT.map(([x]) => tasksHref(x))).toStrictEqual(KEPT.map(([, , tasks]) => tasks));
    expect([listHref(), tasksHref()]).toStrictEqual(['/', '/tasks']);
    expect(PROJECTS.map(([p]) => [projectTasksHref(p), projectTasksHref(p, 'todo')])).toStrictEqual(
      PROJECTS.map(([, first, todo]) => [first, todo]),
    );
  });

  it('writes no empty pick, and a list read back from its URL as it was', () => {
    expect.assertions(3);
    expect(listHref(picksSearch({ view: 'new' }))).toBe('/?view=new');
    expect([picksSearch({}), picksSearch({ view: '', q: '' }), picksSearch({ tag: 'a b', kind: '' })]).toStrictEqual([
      '',
      '',
      '?tag=a+b',
    ]);
    const state = { ...NONE, view: 'fav', tag: 'a b', q: 'x&y' };
    expect(listQueryOf(new URL(listHref(listSearchOf(state, LIST)), 'http://x').search, LIST)).toMatchObject(state);
  });
});

describe(listSearchHref, () => {
  it('takes a page whole’s search to the list of its words, which the list does not write again as it opens', () => {
    expect.assertions(1);
    const opened = SEARCHED.map(([words]) => {
      const href = listSearchHref(words);
      const { open: _open, ...state } = listQueryOf(new URL(href, 'http://x').search, LIST);
      return [words, href, state.q, listSearchOf(state, LIST)];
    });
    expect(opened).toStrictEqual(SEARCHED);
  });
});

// A page frame's search: file and diff as the frame reads them
const FRAME: readonly (readonly [string, string, boolean])[] = [
  ['', '', false],
  ['?', '', false],
  ['?file', '', false],
  ['?file=', '', false],
  ['?file=a/b.html', 'a/b.html', false],
  ['?file=a%20b&diff', 'a b', false],
  ['?diff', '', true],
  ['?diff=', '', true],
  ['?diff&file=x', 'x', false],
  ['?FILE=x&DIFF', '', false],
  ['?file=a&file=b', 'a', false],
];

// A diff's search: from and to, undefined where left out and NaN where no whole number from 1
const PAIRS: readonly (readonly [string, number | undefined, number | undefined])[] = [
  ['', undefined, undefined],
  ['?', undefined, undefined],
  ['?from=1&to=2', 1, 2],
  ['?from', NaN, undefined],
  ['?from=&to=3', NaN, 3],
  ['?from=0&to=2', NaN, 2],
  ['?from=-1', NaN, undefined],
  ['?from=1e3', NaN, undefined],
  ['?from=１', NaN, undefined],
  ['?to=01', undefined, NaN],
  ['?from=+1', NaN, undefined],
  ['?from=x', NaN, undefined],
  ['?from=1&from=2', 1, undefined],
  ['?FROM=2&to=3', undefined, 3],
];

// A page frame's URL and the same with no v
const VERSIONED: readonly (readonly [string, string])[] = [
  ['http://h/a/s/', 'http://h/a/s/'],
  ['http://h/a/s/?v=2', 'http://h/a/s/'],
  ['http://h/a/s/?v', 'http://h/a/s/'],
  ['http://h/a/s/?v=', 'http://h/a/s/'],
  ['http://h/a/s/?V=2', 'http://h/a/s/?V=2'],
  ['http://h/a/s/?file=x&v=2#top', 'http://h/a/s/?file=x#top'],
  ['http://h/a/s/?v=1&v=2&file=a%20b', 'http://h/a/s/?file=a+b'],
  ['http://h/a/s/?file=a+b&v=0', 'http://h/a/s/?file=a+b'],
  ['http://h/a/s/#v=2', 'http://h/a/s/#v=2'],
];

// What a page's message may ask to open, from the admin page at http://127.0.0.1:7325
const OPENED: readonly (readonly [string, boolean])[] = [
  ['/', true],
  ['/a/s', true],
  ['/a/s/', true],
  ['/a/s/?file=x', true],
  ['/a/s/?raw', false],
  ['/a/s/?v=2&raw=', false],
  ['/a/s/?RAW', true],
  ['/a/s/x.html', false],
  ['/a/s/b/', false],
  ['/tasks', false],
  ['/tasks/', false],
  ['/a/', false],
  ['/a//', false],
  ['//evil/', false],
  ['//evil/a/s/', false],
  ['javascript:alert(1)', false],
  ['http://127.0.0.1:7326/', false],
  ['https://127.0.0.1:7325/', false],
  ['/?view=new#x', true],
  ['/a/s/#x', true],
];

describe(frameQueryOf, () => {
  it('reads file, and diff where no file is', () => {
    expect.assertions(1);
    expect(FRAME.map(([search]) => [search, frameQueryOf(search).file, frameQueryOf(search).diff])).toStrictEqual(
      FRAME,
    );
  });
});

describe(pairOf, () => {
  it('reads from and to as whole numbers from 1, telling a key left out from one that is not', () => {
    expect.assertions(1);
    expect(PAIRS.map(([search]) => [search, pairOf(search).from, pairOf(search).to])).toStrictEqual(PAIRS);
  });
});

describe(withoutVersion, () => {
  it('takes v out, and nothing else', () => {
    expect.assertions(1);
    expect(VERSIONED.map(([href]) => [href, withoutVersion(href)])).toStrictEqual(VERSIONED);
  });
});

describe(isScreenHref, () => {
  it('takes the list or a page frame at this origin alone, not a page alone (raw)', () => {
    expect.assertions(1);
    const here = 'http://127.0.0.1:7325';
    expect(OPENED.map(([to]) => [to, isScreenHref(new URL(to, here), here)])).toStrictEqual(OPENED);
  });
});

describe(backOf, () => {
  it('reads the way back to the page list, the task list and a task’s page', () => {
    expect.assertions(3);
    expect(backOf('/?view=new', 'http://127.0.0.1:7325')).toStrictEqual({ href: '/?view=new', to: 'pages', task: '' });
    expect(backOf('/tasks?project=floe', 'http://127.0.0.1:7325')).toStrictEqual({
      href: '/tasks?project=floe',
      to: 'tasks',
      task: '',
    });
    expect(backOf('/tasks?project=floe&task=%23130', 'http://127.0.0.1:7325')).toStrictEqual({
      href: '/tasks?project=floe&task=%23130',
      to: 'task',
      task: '#130',
    });
  });
});

// This tab's URL, a search written in its place, and the URL and search written
const SEARCH_IN_PLACE: readonly (readonly [string, string, string, string])[] = [
  ['http://127.0.0.1:7325/?open=a&view=fav#x', '?view=fav', 'http://127.0.0.1:7325/?view=fav#x', '?view=fav'],
  [
    'http://127.0.0.1:7325/tasks?project=p',
    '?project=p&view=done',
    'http://127.0.0.1:7325/tasks?project=p&view=done',
    '?project=p&view=done',
  ],
  ['http://127.0.0.1:7325/?q=a', '', 'http://127.0.0.1:7325/', ''],
  ['http://127.0.0.1:7325/?q=a', '?', 'http://127.0.0.1:7325/?', ''],
  ['http://127.0.0.1:7325/', '?q=%21%7E%27%28%29', 'http://127.0.0.1:7325/?q=%21%7E%27%28%29', '?q=%21%7E%27%28%29'],
  ['http://127.0.0.1:7325/', '?q=a b', 'http://127.0.0.1:7325/?q=a%20b', '?q=a%20b'],
];

describe(withSearch, () => {
  it('writes the search in place of the URL’s own, keeping its path and fragment', () => {
    expect.assertions(1);
    expect(
      SEARCH_IN_PLACE.map(([href, search]) => {
        const url = withSearch(href, search);
        return [href, search, url.toString(), url.search];
      }),
    ).toStrictEqual(SEARCH_IN_PLACE);
  });
});
