import type { BootScreen, Screen } from '@/types/screen';
import type { State } from '@/types/task';
import type { ListState } from '@/utils/list-view';
import { stateMarked } from '@/utils/tasks-of';

// The URLs of a page. These alone write them: the frame URL of an entry, or of a folder's page (file), and the page
// alone at its own URL. v is a version of a stored page other than the latest

// The pages' API: GET lists them, and /{slug} and what is under it is one page's
export const PAGES_API = '/api/pages';
export const TASKS_PATH = '/tasks';

export interface PageAt {
  slug: string;
  file?: string;
  v?: number;
  // The page of version v marked against version from, of the pair /diff answered with key
  from?: number;
  key?: string;
}

export const pageHref = (x: PageAt): string =>
  x.file ? `/a/${x.slug}/?file=${encodeURIComponent(x.file)}` : `/a/${x.slug}/${x.v ? `?v=${x.v}` : ''}`;

export const rawHref = (x: PageAt): string =>
  x.file
    ? `/a/${x.slug}/${x.file.split('/').map(encodeURIComponent).join('/')}`
    : `/a/${x.slug}/?raw${x.v ? `&v=${x.v}` : ''}${x.from ? `&from=${x.from}&key=${encodeURIComponent(x.key ?? '')}` : ''}`;

export const diffHref = (slug: string, from?: number, to?: number): string =>
  `/a/${slug}/?diff${from ? `&from=${from}&to=${to ?? ''}` : ''}`;

export const downloadHref = (x: PageAt): string => `${PAGES_API}/${x.slug}/download${x.v ? `?v=${x.v}` : ''}`;

// A task's URL: by the query, as / may be in either part of its name
export const taskHref = (task: { project: string; name: string }): string =>
  `${TASKS_PATH}?${new URLSearchParams({ project: task.project, task: task.name }).toString()}`;

// The keys of the page list's and the task screens' URLs, of this tab's URL or of one kept, read by URLSearchParams

// taskOf is the task a task's page names, '' for none: no task has an empty name
export const taskOf = (search: string): string => new URLSearchParams(search).get('task') ?? '';

export const screenOf = (boot: { screen: BootScreen }, search: string): Screen => {
  if (boot.screen !== 'tasks') return boot.screen;
  return taskOf(search) ? 'taskPage' : 'taskList';
};

const KINDS = ['page', 'link', 'folder'];
const LIST_VIEWS = ['new', 'fav', 'archived'];

interface ListBoot {
  screen: BootScreen;
  states: readonly State[];
}

// firstViewOf is the view a list's URL that names none is at: all pages, or the task list's first state
export const firstViewOf = (boot: ListBoot): string =>
  boot.screen === 'tasks' ? stateMarked(boot.states, 'first') : 'all';

// openOf is the folders a list's URL opens (open=), each a slug or slug:dir
export const openOf = (search: string): string[] => new URLSearchParams(search).getAll('open');

// listQueryOf reads a list's query: the view and the picks, what the task list has not left out, and open=. A view or
// kind that is none of them is the default
export function listQueryOf(search: string, boot: ListBoot): ListState & { open: string[] } {
  const tasks = boot.screen === 'tasks';
  const p = new URLSearchParams(search);
  if (tasks) for (const key of ['kind', 'template', 'tag', 'q']) p.delete(key);
  const views = tasks ? boot.states.map((s) => s.name) : LIST_VIEWS;
  const view = p.get('view') ?? '';
  const kind = p.get('kind') ?? '';
  return {
    view: views.includes(view) ? view : firstViewOf(boot),
    kind: KINDS.includes(kind) ? kind : '',
    template: p.get('template') ?? '',
    project: p.get('project') ?? '',
    tag: p.get('tag') ?? '',
    q: p.get('q') ?? '',
    open: openOf(search),
  };
}

// Where a page whole goes back to, as its button says it: the page list, the task list, or a task's page
export interface Back {
  href: string;
  to: 'pages' | 'tasks' | 'task';
  task: string;
}

// backOf reads the way back kept, a path and query of this origin
// LIMIT: the name is the one in the URL kept: a task gone since, or a page moved to another, still says it; the screen
// it leads to tells. Read the task if that comes to mislead
export function backOf(kept: string, origin: string): Back {
  const url = new URL(kept, origin);
  const task = taskOf(url.search);
  const href = url.pathname + url.search;
  if (url.pathname !== TASKS_PATH) return { href, to: 'pages', task: '' };
  return { href, to: task ? 'task' : 'tasks', task };
}

// picksSearch writes the picks of a list that are not empty as a query, '' for none
export function picksSearch(picks: Partial<ListState>): string {
  const search = new URLSearchParams(Object.entries(picks).filter(([, value]) => value)).toString();
  return search ? `?${search}` : '';
}

// listSearchOf writes a list's query as listQueryOf reads it, its defaults (the first view, no pick, no search) left out
export const listSearchOf = (state: ListState, boot: ListBoot): string =>
  picksSearch({ ...state, view: state.view === firstViewOf(boot) ? '' : state.view, q: state.q.trim() });

// withSearch is href with search, a query as listSearchOf writes it, in place of its own
export function withSearch(href: string, search: string): URL {
  const url = new URL(href);
  url.search = search;
  return url;
}

// listHref is the page list at search, a query as picksSearch writes it or as it was kept
export const listHref = (search = ''): string => `/${search}`;

// listSearchHref is the page list searching for words, cut at both ends; the list alone for none
export const listSearchHref = (words: string): string => listHref(picksSearch({ q: words.trim() }));

// tasksHref is the task list at search, a query as it was kept or as projectTasksHref writes it
export const tasksHref = (search = ''): string => `${TASKS_PATH}${search}`;

// projectTasksHref is the task list of project at view, '' for its first
export const projectTasksHref = (project: string, view = ''): string =>
  tasksHref(`?${new URLSearchParams(view ? { project, view } : { project }).toString()}`);

// The keys of a page's frame URL, read by URLSearchParams: file, a folder's page's, which a diff gives way to; from and
// to, the diff's pair

// frameQueryOf is the file the frame shows ('' for none) and whether it shows the diff of the page's versions
export function frameQueryOf(search: string): { file: string; diff: boolean } {
  const query = new URLSearchParams(search);
  return { file: query.get('file') ?? '', diff: !query.has('file') && query.has('diff') };
}

// pairOf is the diff's pair search asks for: undefined where it is left out, NaN where it is no whole number from 1
export function pairOf(search: string): { from: number | undefined; to: number | undefined } {
  const query = new URLSearchParams(search);
  const asked = (name: string) => {
    const value = query.get(name);
    if (value === null) return undefined;
    return /^[1-9][0-9]*$/.test(value) ? Number(value) : Number.NaN;
  };
  return { from: asked('from'), to: asked('to') };
}

// withoutVersion is href with no v
export function withoutVersion(href: string): string {
  const url = new URL(href);
  url.searchParams.delete('v');
  return url.href;
}

// isScreenHref tells whether to is, at the origin here, the page list or a page's frame: not a page alone (raw)
export const isScreenHref = (to: URL, here: string): boolean =>
  to.origin === here && /^\/(a\/[^/]+\/?)?$/.test(to.pathname) && !to.searchParams.has('raw');
