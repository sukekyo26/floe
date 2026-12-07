import { describe, expect, it, vi } from 'vitest';

import { setBoot, type Boot } from '@/config/boot';
import { createClient } from '@/lib/api-client';
import { createStore } from '@/lib/store';
import type { Pages, PagesState } from '@/stores/pages';
import { createTaskWrites } from '@/stores/tasks';
import type { TaskWritten } from '@/types/task';

vi.stubGlobal('window', globalThis);

const boot = (screen: Boot['screen']) =>
  ({
    screen,
    messages: {
      ui_task_no_rev: 'no rev',
      ui_task_stale: 'stale: %s',
      ui_http_error: '%s (%d)',
      ui_http_status: 'HTTP %d',
    },
  }) as unknown as Boot;

// The list's store as the writes reach it: what they call, in order
function made(screen: Boot['screen'], answer: Response | Error) {
  setBoot(boot(screen));
  const called: string[] = [];
  const sent: string[] = [];
  vi.stubGlobal('fetch', (_url: string, init?: RequestInit) => {
    sent.push(typeof init?.body === 'string' ? init.body : '');
    return answer instanceof Error ? Promise.reject(answer) : Promise.resolve(answer);
  });
  const pages = {
    state: createStore<PagesState>({
      read: true,
      entries: [],
      tasks: { error: '', tasks: {}, raw: '' },
      readWhy: '',
      drawWhy: '',
    }),
    load: () => {
      called.push('load');
      return Promise.resolve();
    },
    rereadTasks: () => {
      called.push('rereadTasks');
      return Promise.resolve();
    },
    takeTasks: (written: readonly TaskWritten[]) => {
      called.push(`takeTasks ${written.map((w) => w.task).join()}`);
    },
  } as unknown as Pages;
  return { writes: createTaskWrites({ client: createClient(), pages, boot: () => boot(screen) }), called, sent };
}

describe(createTaskWrites, () => {
  it('sends no write of a task said to be there with no rev', async () => {
    expect.assertions(2);
    const { writes, sent } = made('tasks', new Response('{}'));
    await expect(writes.writeTask('p', 'x', { new: false })).resolves.toMatchObject({ ok: false, refusal: 'no rev' });
    expect(sent).toStrictEqual([]);
  });

  it('reads the list again when refused as stale, a frame its tasks too', async () => {
    expect.assertions(2);
    const list = made('tasks', new Response('changed', { status: 409 }));
    await list.writes.writeTask('p', 'x', { new: false, rev: 1 });
    expect(list.called).toStrictEqual(['load']);
    const frame = made('frame', new Response('changed', { status: 409 }));
    await frame.writes.writeTask('p', 'x', { new: false, rev: 1 });
    expect(frame.called).toStrictEqual(['rereadTasks', 'load']);
  });

  it('says a refusal as the server words it, a stale one with the list read again and what to do next', async () => {
    expect.assertions(5);
    const refusal = async (answer: Response) =>
      (await made('tasks', answer).writes.writeTask('p', 'x', { new: false, rev: 1 })).refusal;
    await expect(refusal(new Response('changed', { status: 409 }))).resolves.toBe('stale: changed');
    await expect(refusal(new Response('no', { status: 400 }))).resolves.toBe('no');
    await expect(refusal(Response.json({ tasks: [], pages: [] }))).resolves.toBe('');
    await expect(refusal(new Response('', { status: 500 }))).resolves.toBe('HTTP 500');
    // A page's task is told so too, not with the status put before
    await expect(
      made('tasks', new Response('no', { status: 404 })).writes.changePageTask('a', { pin: true }),
    ).resolves.toBe('no');
  });

  it('puts in the tasks a write answers with, and tells the rev of the first', async () => {
    expect.assertions(2);
    const answer = { tasks: [{ taskProject: 'p', task: 'x', row: { state: 'todo', at: 't', rev: 4 } }], pages: [] };
    const { writes, called } = made('tasks', Response.json(answer));
    await expect(writes.writeTask('p', 'x', { new: true })).resolves.toMatchObject({ ok: true, rev: 4 });
    expect(called).toStrictEqual(['takeTasks x']);
  });

  it('puts a page on no category by sending the category empty, not leaving it out', async () => {
    expect.assertions(1);
    const { writes, sent } = made('tasks', Response.json({ tasks: [], pages: [] }));
    await writes.putPageOn({ slug: 'memo' }, '#12', { new: false, rev: 7 }, '');
    expect(sent).toStrictEqual(['{"slugs":["memo"],"task":"#12","category":"","new":false,"rev":7}']);
  });

  it('answers a server not reached as a refusal of status 0, its words alone for a page', async () => {
    expect.assertions(3);
    const { writes, called } = made('tasks', new TypeError('Failed to fetch'));
    await expect(writes.writeTask('p', 'x', { new: false, rev: 1 })).resolves.toMatchObject({
      ok: false,
      status: 0,
      refusal: 'Failed to fetch',
    });
    await expect(writes.changePageTask('a', { pin: true })).resolves.toBe('Failed to fetch');
    expect(called).toStrictEqual([]);
  });

  it('takes a write answered of JSON it cannot read as written, of nothing told', async () => {
    expect.assertions(1);
    const { writes } = made('tasks', new Response('x'));
    await expect(writes.writeTask('p', 'x', { new: false, rev: 1 })).resolves.toMatchObject({
      ok: true,
      status: 200,
      rev: null,
      pages: [],
      written: [],
    });
  });
});
