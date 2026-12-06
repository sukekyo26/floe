import { describe, expect, it } from 'vitest';

import type { State } from '@/types/task';
import { backOf } from '@/utils/back';
import type { ListState } from '@/utils/list-view';
import {
  diffHref,
  downloadHref,
  listHref,
  listQueryOf,
  listSearchOf,
  openOf,
  pageHref,
  picksSearch,
  projectTasksHref,
  rawHref,
  screenOf,
  tasksHref,
  taskHref,
  taskOf,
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

// The screens' URLs as they were written by hand before they were written here: what they make must not change by a
// letter
const KEPT = [
  '',
  '?',
  '?&',
  '?view=new',
  '?view=fav&kind=folder&q=a+b',
  '?x=1&view=archived',
  '?q=%E3%81%82',
  '?project=p%2Fq&tag=',
];
const PROJECTS = ['p', 'p/q', '', 'a b', '日本', '&#=+%', "!~'()"];

describe(listHref, () => {
  it('writes the screens’ URLs letter for letter as they were written by hand', () => {
    expect.assertions(5);
    expect(KEPT.map((x) => listHref(x))).toStrictEqual(KEPT.map((x) => `/${x}`));
    expect(KEPT.map((x) => tasksHref(x))).toStrictEqual(KEPT.map((x) => `/tasks${x}`));
    expect([listHref(), tasksHref()]).toStrictEqual(['/', '/tasks']);
    expect(PROJECTS.map((p) => projectTasksHref(p))).toStrictEqual(
      PROJECTS.map((p) => `/tasks?${new URLSearchParams({ project: p }).toString()}`),
    );
    expect(PROJECTS.map((p) => projectTasksHref(p, 'todo'))).toStrictEqual(
      PROJECTS.map((p) => {
        const to = new URLSearchParams({ project: p });
        to.set('view', 'todo');
        return `/tasks?${to.toString()}`;
      }),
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

  it('takes a page whole’s search to the same list, written another way: the list writes it again as it opens', () => {
    expect.assertions(2);
    const words = ['a b', 'a+b', '100%', 'a&b', '#1', 'あいう', "!~'()", '  a  ', ''];
    const was = words.map((w) => new URL(`/?q=${encodeURIComponent(w.trim())}`, 'http://x').search);
    const now = words.map((w) => new URL(listHref(picksSearch({ q: w.trim() })), 'http://x').search);
    expect(now.map((x) => listQueryOf(x, LIST))).toStrictEqual(was.map((x) => listQueryOf(x, LIST)));
    const opened = (search: string) => {
      const { open: _open, ...state } = listQueryOf(search, LIST);
      return listSearchOf(state, LIST);
    };
    expect(now.map(opened)).toStrictEqual(was.map(opened));
  });
});
