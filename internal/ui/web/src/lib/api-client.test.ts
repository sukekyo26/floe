import { describe, expect, it, vi } from 'vitest';

import { setBoot, type Boot } from '@/config/boot';
import { createClient, getJSON, send, type Client } from '@/lib/api-client';

// The page's window is the global one, as in a browser, so that window.fetch is the fetch a test stubs
vi.stubGlobal('window', globalThis);

// A fetch whose writes' answers hold their bodies until body settles; a GET answers at once
const holdingWrites = (body: Promise<string>) => (_url: string, init?: RequestInit) =>
  Promise.resolve(
    init?.method && init.method !== 'GET'
      ? ({ status: 200, statusText: '', headers: new Headers(), text: () => body } as unknown as Response)
      : new Response('list'),
  );

// A fetch that answers with each of answers in turn
function inTurn(answers: Response[]) {
  let next = 0;
  return () => Promise.resolve(answers[next++] ?? new Response('no more answers', { status: 599 }));
}

describe(createClient, () => {
  it('looks window.fetch up at each call, so that one replaced after the page loaded is the one asked', async () => {
    expect.assertions(1);
    const { api } = createClient();
    const asked: string[] = [];
    vi.stubGlobal('fetch', () => {
      asked.push('first');
      return Promise.resolve(new Response('a'));
    });
    await api('/x');
    vi.stubGlobal('fetch', () => {
      asked.push('second');
      return Promise.resolve(new Response('b'));
    });
    await api('/x');
    expect(asked).toStrictEqual(['first', 'second']);
  });

  it('tells the server reached by an answer, an HTTP error too, down by a throw, and nothing by a time limit or a call off', async () => {
    expect.assertions(5);
    const { api, reached } = createClient();
    vi.stubGlobal('fetch', () => Promise.resolve(new Response('no', { status: 500 })));
    await api('/x');
    vi.stubGlobal('fetch', () => Promise.reject(new DOMException('slow', 'TimeoutError')));
    await expect(api('/x')).rejects.toThrow('slow');
    vi.stubGlobal('fetch', () => Promise.reject(new DOMException('off', 'AbortError')));
    await expect(api('/x')).rejects.toThrow('off');
    const kept = reached.get();
    vi.stubGlobal('fetch', () => Promise.reject(new TypeError('Failed to fetch')));
    await expect(api('/x')).rejects.toThrow('Failed to fetch');
    expect(kept).toBe(true);
    expect(reached.get()).toBe(false);
  });

  it('holds noWrites until every write has read its answer, and counts no GET', async () => {
    expect.assertions(4);
    const { api, noWrites, writesSent } = createClient();
    const body = Promise.withResolvers<string>();
    vi.stubGlobal('fetch', holdingWrites(body.promise));
    await api('/x');
    expect(noWrites()).toBeNull();
    const written = api('/x', { method: 'PATCH' });
    const waits = noWrites();
    let free = false;
    void waits?.then(() => {
      free = true;
    });
    await new Promise((go) => {
      setTimeout(go, 1);
    });
    expect(free).toBe(false);
    body.resolve('done');
    await written;
    await waits;
    expect(free).toBe(true);
    expect(writesSent()).toBe(1);
  });

  it('makes the answer of a write with no body anew with none', async () => {
    expect.assertions(1);
    const { api } = createClient();
    vi.stubGlobal('fetch', inTurn([204, 205, 304].map((status) => new Response(null, { status }))));
    const got = [];
    for (let i = 0; i < 3; i++) got.push((await api('/x', { method: 'DELETE' })).status);
    expect(got).toStrictEqual([204, 205, 304]);
  });
});

describe(getJSON, () => {
  it('reads the JSON of an answer that is ok, and throws the refusal of one that is not in the server’s words alone', async () => {
    expect.assertions(3);
    setBoot({ messages: { ui_http_status: 'HTTP %d' } } as unknown as Boot);
    const answering = (res: Response) => ({ api: () => Promise.resolve(res) }) as unknown as Client;
    await expect(getJSON(answering(new Response('{"a":1}')), '/x')).resolves.toStrictEqual({ a: 1 });
    await expect(getJSON(answering(new Response('locked', { status: 500 })), '/x')).rejects.toThrow(/^locked$/);
    await expect(getJSON(answering(new Response(' ', { status: 502 })), '/x')).rejects.toThrow(/^HTTP 502$/);
  });
});

describe(send, () => {
  it('says a refusal in the server’s words alone, its status when they are none, and nothing of a write taken', async () => {
    expect.assertions(4);
    setBoot({ messages: { ui_http_status: 'HTTP %d' } } as unknown as Boot);
    const answering = (res: Response) => ({ api: () => Promise.resolve(res) }) as unknown as Client;
    const put = { method: 'PUT' };
    await expect(send(answering(new Response('bad', { status: 400 })), '/x', put)).resolves.toStrictEqual({
      status: 400,
      text: 'bad',
      words: 'bad',
    });
    await expect(send(answering(new Response('', { status: 500 })), '/x', put)).resolves.toMatchObject({
      words: 'HTTP 500',
    });
    await expect(send(answering(new Response(' \n', { status: 502 })), '/x', put)).resolves.toMatchObject({
      words: 'HTTP 502',
    });
    await expect(send(answering(new Response('{"a":1}', { status: 201 })), '/x', put)).resolves.toStrictEqual({
      status: 201,
      text: '{"a":1}',
      words: '',
    });
  });

  it('never throws: a server not reached is status 0 and the browser’s words, words of its own when the throw has none', async () => {
    expect.assertions(4);
    setBoot({ messages: { ui_server_down: 'down' } } as unknown as Boot);
    const throwing = (err: Error) => ({ api: () => Promise.reject(err) }) as unknown as Client;
    const put = { method: 'PUT' };
    await expect(send(throwing(new TypeError('Failed to fetch')), '/x', put)).resolves.toStrictEqual({
      status: 0,
      text: '',
      words: 'Failed to fetch',
    });
    await expect(send(throwing(new DOMException('cut', 'AbortError')), '/x', put)).resolves.toMatchObject({
      words: 'cut',
    });
    await expect(send(throwing(new Error('')), '/x', put)).resolves.toMatchObject({ status: 0, words: 'down' });
    // A fetch called off by abort('') throws its reason, the string
    await expect(send(throwing('' as unknown as Error), '/x', put)).resolves.toMatchObject({
      status: 0,
      words: 'down',
    });
  });
});
