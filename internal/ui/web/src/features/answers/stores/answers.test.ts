import { describe, expect, it, vi } from 'vitest';

import { testBoot } from '@/components/test-boot';
import {
  askFirst,
  answered,
  clampPane,
  createAnswers,
  keepOpen,
  PANE_MIN,
  standing,
  takeOpen,
  type AnswerPage,
  type AnswersState,
  type Question,
} from '@/features/answers/stores/answers';
import type { Client } from '@/lib/api-client';
import { createStore } from '@/lib/store';
import type { Kept } from '@/lib/storage';
import { testTab } from '@/stores/test-tab';
import { PAGES_API } from '@/utils/page-urls';

const asked: Question = {
  id: 'q',
  number: 1,
  question: 'Q?',
  options: ['A', 'B'],
  many: false,
  recommend: '',
  shown: { question: 'Q?', options: ['A', 'B'] },
  answer: null,
};
const page = (version: number): AnswerPage => ({ version, confirmed: false, questions: [asked] });

// A server answering the reads in turn, the last again once all are given, and every write with write
function server(
  reads: (() => Promise<Response>)[],
  write: (init: RequestInit, url: string) => Promise<Response>,
): Client {
  let n = 0;
  const api = (url: string, init?: RequestInit) =>
    init?.method ? write(init, url) : (reads[Math.min(n++, reads.length - 1)] ?? json('none', 500))();
  return { api } as unknown as Client;
}
const kept: Kept = { read: () => null, write: () => undefined, remove: () => undefined };
const json =
  (v: unknown, status = 200) =>
  () =>
    Promise.resolve(new Response(JSON.stringify(v), { status }));

// A browser's storage held in held
const keptIn = (held: Map<string, string>): Kept => ({
  read: (key) => held.get(key) ?? null,
  write: (key, value) => {
    held.set(key, value);
  },
  remove: (key) => {
    held.delete(key);
  },
});

// A write that fails once fail is called
function failing() {
  let fail: (err: Error) => void = () => undefined;
  const write = () =>
    new Promise<Response>((_ok, no: (err: Error) => void) => {
      fail = no;
    });
  return {
    write,
    fail: (err: Error) => {
      fail(err);
    },
  };
}

describe(answered, () => {
  it('counts the questions answered as they are, none stale', () => {
    expect.assertions(1);
    const at = { picked: ['A'], text: '', at: '', version: 1 };
    expect(
      answered([
        { ...asked, answer: { ...at, stale: false } },
        { ...asked, answer: { ...at, stale: true } },
        { ...asked, answer: null },
      ]),
    ).toBe(1);
  });
});

describe(standing, () => {
  const kept1 = { picked: ['A'], text: '', at: 'now', version: 1, stale: false };
  const none = { ...asked, id: 'none' };
  const done = { ...asked, id: 'done', answer: kept1 };
  const stale = { ...asked, id: 'stale', answer: { ...kept1, stale: true } };
  const asking = { ...asked, id: 'asking', query: { text: 'Why?', at: 'now', reply: '' } };
  const replied = { ...asked, id: 'replied', query: { text: 'Why?', at: 'now', reply: 'So.' } };
  const decided = { ...done, id: 'decided', decided: 'A' };
  const commented = (reply = '') => [
    { id: 'c.1', pointer: '/a', line: 1, head: 'a', text: 'w', at: 'now', version: 1, reply, lost: false },
  ];
  // at is the state of a page of change, the questions left to answer, and whether a reply is to come
  const at = (change: Partial<AnswerPage>) => {
    const got = standing({ ...page(1), ...change });
    return got && [got.state, got.left, got.reply].join(' ');
  };

  it('tells, while the user tells the agent, what is not told once every question is answered or asked back on', () => {
    expect.assertions(1);
    expect([
      at({ questions: [done] }),
      at({ questions: [done], read: 'changed' }),
      at({ questions: [none, asking] }),
      at({ questions: [done, asking] }),
      at({ questions: [none], comments: commented() }),
      at({ questions: [none, done] }),
      at({ questions: [none, done], read: 'changed' }),
      at({ questions: [none, none] }),
      at({ questions: [stale, done], read: 'read' }),
      at({ questions: [replied], read: 'read' }),
      at({ questions: [none, asking], read: 'read' }),
      at({ questions: [done, asking], read: 'read' }),
      at({ questions: [done], comments: commented(), read: 'read' }),
      at({ questions: [done], comments: commented('So.'), read: 'read' }),
    ]).toStrictEqual([
      'untold 0 false',
      'untold 0 false',
      'todo 1 true',
      'untold 0 true',
      'todo 1 true',
      'todo 1 false',
      'todo 1 false',
      'todo 2 false',
      'todo 1 false',
      'todo 1 false',
      'todo 1 true',
      'replying 0 true',
      'replying 0 true',
      'read 0 false',
    ]);
  });

  it('has the answers confirmed while agents wait for them, what is written after the read told by the user', () => {
    expect.assertions(1);
    const wait = { waitAnswers: true };
    const confirmed = { ...wait, confirmed: true, questions: [done] };
    expect([
      at({ ...confirmed, comments: commented(), read: 'changed' }),
      at({ ...confirmed }),
      at({ ...confirmed, comments: commented(), read: 'read' }),
      at({ ...confirmed, read: 'read' }),
      at({ ...wait, questions: [none, asking] }),
      at({ ...wait, questions: [done, asking] }),
      at({ ...wait, questions: [done] }),
      at({ ...wait, questions: [done], comments: commented() }),
    ]).toStrictEqual([
      'untold 0 true',
      'waiting 0 false',
      'replying 0 true',
      'read 0 false',
      'todo 1 true',
      'replying 0 true',
      'ready 0 false',
      'ready 0 true',
    ]);
  });

  it('says nothing of a page with no question to answer and no comment, and is told by the user of its comments', () => {
    expect.assertions(1);
    const alone = (waitAnswers: boolean) => [
      at({ waitAnswers, questions: [decided] }),
      at({ waitAnswers, questions: [decided], comments: commented() }),
      at({ waitAnswers, questions: [decided], comments: commented(), read: 'read' }),
      at({ waitAnswers, questions: [], comments: commented('So.'), read: 'read' }),
      at({ waitAnswers, questions: [], comments: commented('So.') }),
    ];
    const told = [null, 'untold 0 true', 'replying 0 true', 'read 0 false', 'read 0 false'];
    expect([alone(false), alone(true)]).toStrictEqual([told, told]);
  });
});

describe(clampPane, () => {
  it('keeps the pane from 280 px to half the window, up to 640 px, never under 280', () => {
    expect.assertions(4);
    expect(clampPane(100, 1400)).toBe(PANE_MIN);
    expect(clampPane(900, 1400)).toBe(640);
    expect(clampPane(600, 1000)).toBe(500);
    expect(clampPane(400, 400)).toBe(PANE_MIN);
  });
});

describe(takeOpen, () => {
  it('opens the pane once, at the tab kept, for the page a link kept, and not for another', () => {
    expect.assertions(1);
    const tab = keptIn(new Map());
    keepOpen('asks', 'comments', tab);
    const first = [takeOpen('asks', tab), takeOpen('asks', tab)];
    keepOpen('asks', 'answers', tab);
    expect([...first, takeOpen('other', tab), takeOpen('asks', tab)]).toStrictEqual(['comments', null, null, null]);
  });
});

describe(createAnswers, () => {
  it('keeps the pane folded with its width in one key, read again by the next page', () => {
    expect.assertions(2);
    const held = new Map<string, string>();
    const memory = keptIn(held);
    const a = createAnswers({ kept: memory, client: server([json(page(1))], json('', 500)) });
    a.pane.setWidth(420);
    a.fold(true);
    expect(held.get('floe.answersPane')).toBe('{"width":420,"open":false}');
    expect(createAnswers({ kept: memory }).pane.side().get()).toStrictEqual({ width: 420, open: false });
  });

  it('sends the options picked with the words written, of the version read, and shows the answer kept', async () => {
    expect.assertions(2);
    testBoot();
    let sent = '';
    const kept1 = { picked: [], text: 'Black', at: 'now', version: 1, stale: false };
    const a = createAnswers({
      kept,
      client: server([json(page(1))], (init) => {
        sent = init.body as string;
        return json(kept1)();
      }),
    });
    await a.load('s');
    await a.pick('q', [], 'Black');
    expect(JSON.parse(sent)).toStrictEqual({ picked: [], text: 'Black', version: 1 });
    expect(a.state.get().page?.questions[0]?.answer).toStrictEqual(kept1);
  });

  it('asks back on a question in place of its answer, and takes it away, each by the path of its queries', async () => {
    expect.assertions(3);
    testBoot();
    const sent: string[] = [];
    const query = { text: 'Why?', at: 'now', reply: '' };
    const answeredPage = {
      ...page(1),
      questions: [{ ...asked, answer: { picked: ['A'], text: '', at: 'now', version: 1, stale: false } }],
    };
    const replies = [json(query), () => Promise.resolve(new Response(null, { status: 204 }))];
    const a = createAnswers({
      kept,
      client: server([json(answeredPage)], (init, url) => {
        sent.push([init.method, url, init.body as string | undefined].join(' '));
        return (replies.shift() as () => Promise<Response>)();
      }),
    });
    await a.load('s');
    await a.query('q', 'Why?');
    expect(a.state.get().page?.questions[0]).toMatchObject({ answer: null, query });
    await a.unquery('q');
    expect(a.state.get().page?.questions[0]?.query).toBeUndefined();
    expect(sent).toStrictEqual([
      `PUT ${PAGES_API}/s/queries/q {"text":"Why?","version":1}`,
      `DELETE ${PAGES_API}/s/queries/q?version=1 `,
    ]);
  });

  it('confirms the answers of the version read, and an answer written or taken away since takes the confirming away', async () => {
    expect.assertions(4);
    testBoot();
    const sent: string[] = [];
    const kept1 = { picked: ['A'], text: '', at: 'now', version: 1, stale: false };
    const none = () => Promise.resolve(new Response(null, { status: 204 }));
    // The writes' answers in turn: confirm, pick, pick, confirm, clear
    const answers = [none, json(kept1), json(kept1), none, none];
    const a = createAnswers({
      kept,
      client: server([json(page(1))], (init) => {
        sent.push(`${String(init.method)} ${init.body as string}`);
        return (answers.shift() as () => Promise<Response>)();
      }),
    });
    await a.load('s');
    await a.confirm();
    expect([sent, a.state.get().page?.confirmed, a.state.get().said]).toStrictEqual([
      ['PUT {"version":1}'],
      true,
      'ui_answer_confirmed_said:undefined',
    ]);
    await a.pick('q', [0], '');
    expect([a.state.get().page?.confirmed, a.state.get().said]).toStrictEqual([
      false,
      'ui_answer_unconfirmed_said:undefined',
    ]);
    await a.pick('q', [0], '');
    expect(a.state.get().said).toBe('ui_answer_saved:undefined');
    await a.confirm();
    await a.clear('q');
    expect([a.state.get().page?.confirmed, a.state.get().said]).toStrictEqual([
      false,
      'ui_answer_unconfirmed_said:undefined',
    ]);
  });

  it('reads after a write what the server tells of the answers, not waited for, the last read alone taken', async () => {
    expect.assertions(3);
    testBoot();
    const kept1 = { picked: ['A'], text: '', at: 'now', version: 1, stale: false };
    // The reads after the two writes answer in the other order: the first one's, older, comes last
    let first: (r: Response) => void = () => undefined;
    const reads = [
      json(page(1)),
      () => new Promise<Response>((ok) => (first = ok)),
      json({ ...page(1), answered: true }),
    ];
    const a = createAnswers({ kept, client: server(reads, json(kept1)) });
    await a.load('s');
    await expect(a.pick('q', [0], '')).resolves.toBe(true);
    expect(a.state.get().page?.answered).toBe(false);
    await a.pick('q', [1], '');
    await vi.waitUntil(() => a.state.get().page?.answered === true);
    first(new Response(JSON.stringify(page(1))));
    await new Promise((next) => setTimeout(next, 0));
    expect(a.state.get().page?.answered).toBe(true);
  });

  it('holds every question answered unknown from a write till the server tells it again', async () => {
    expect.assertions(2);
    testBoot();
    let answerRead: (r: Response) => void = () => undefined;
    const a = createAnswers({
      kept,
      shown: () => testTab().doc as unknown as Document,
      client: server(
        [json({ ...page(1), answered: true }), () => new Promise<Response>((ok) => (answerRead = ok))],
        () => Promise.resolve(new Response(null, { status: 204 })),
      ),
    });
    await a.load('s');
    await a.clear('q');
    const between = a.state.get().page?.answered;
    answerRead(new Response(JSON.stringify({ ...page(1), answered: false })));
    expect(between).toBe(false);
    await new Promise((next) => setTimeout(next, 0));
    expect(a.state.get().page?.answered).toBe(false);
  });

  it('drops a read under way when a write is sent, though it answers first, and says the confirming taken away', async () => {
    expect.assertions(1);
    testBoot();
    const kept1 = { picked: ['A'], text: '', at: 'now', version: 1, stale: false };
    const confirmed = { ...page(1), confirmed: true, read: 'read' as const, answered: true };
    let answerRead: (r: Response) => void = () => undefined;
    let answerWrite: (r: Response) => void = () => undefined;
    const a = createAnswers({
      kept,
      shown: () => testTab().doc as unknown as Document,
      pollMs: 1,
      client: server(
        [json(confirmed), () => new Promise<Response>((ok) => (answerRead = ok))],
        () => new Promise<Response>((ok) => (answerWrite = ok)),
      ),
    });
    await a.load('s');
    a.state.set({ ...a.state.get(), page: { ...confirmed, read: '' } });
    const stop = a.watch();
    await new Promise((next) => setTimeout(next, 10));
    stop();
    const written = a.pick('q', [0], '');
    answerRead(new Response(JSON.stringify({ ...page(1), answered: true })));
    await new Promise((next) => setTimeout(next, 0));
    answerWrite(new Response(JSON.stringify(kept1)));
    await written;
    expect([a.state.get().page?.confirmed, a.state.get().said]).toStrictEqual([
      false,
      'ui_answer_unconfirmed_said:undefined',
    ]);
  });

  it('takes nothing of a read of a version since', async () => {
    expect.assertions(1);
    testBoot();
    const kept1 = { picked: ['A'], text: '', at: 'now', version: 1, stale: false };
    const b = createAnswers({
      kept,
      client: server([json(page(1)), json({ ...page(2), answered: true })], json(kept1)),
    });
    await b.load('s');
    await b.pick('q', [0], '');
    await new Promise((next) => setTimeout(next, 0));
    expect([b.state.get().page?.version, b.state.get().page?.answered]).toStrictEqual([1, false]);
  });

  it('reads the answers again while confirmed and not read, the tab shown and no newer version waiting, till stopped', async () => {
    expect.assertions(5);
    testBoot();
    vi.useFakeTimers();
    const tab = testTab();
    let n = 0;
    const counted = (p: AnswerPage) => () => {
      n++;
      return json(p)();
    };
    const confirmed = { ...page(1), confirmed: true, waitAnswers: true };
    const a = createAnswers({
      kept,
      shown: () => tab.doc as unknown as Document,
      pollMs: 3000,
      client: server(
        [
          json(page(1)),
          counted(confirmed),
          counted(confirmed),
          counted(confirmed),
          counted({ ...confirmed, read: 'read' }),
        ],
        json('', 500),
      ),
    });
    await a.load('s');
    const stop = a.watch();
    await vi.advanceTimersByTimeAsync(3000);
    expect(n).toBe(0);
    a.state.set({ ...a.state.get(), page: confirmed });
    await vi.advanceTimersByTimeAsync(3000);
    expect(n).toBe(1);
    tab.doc.hidden = true;
    await vi.advanceTimersByTimeAsync(3000);
    a.state.set({ ...a.state.get(), newer: page(2) });
    tab.doc.hidden = false;
    await vi.advanceTimersByTimeAsync(3000);
    expect(n).toBe(1);
    a.state.set({ ...a.state.get(), newer: null });
    tab.show();
    await vi.advanceTimersByTimeAsync(0);
    await vi.advanceTimersByTimeAsync(3000);
    await vi.advanceTimersByTimeAsync(3000);
    expect([n, a.state.get().page?.read]).toStrictEqual([4, 'read']);
    await vi.advanceTimersByTimeAsync(3000);
    stop();
    a.state.set({ ...a.state.get(), page: confirmed });
    await vi.advanceTimersByTimeAsync(6000);
    tab.show();
    expect(n).toBe(4);
    vi.useRealTimers();
  });

  it('comments on a place and takes the comment away, each of the version read, the confirming kept', async () => {
    expect.assertions(3);
    testBoot();
    const sent: string[] = [];
    const c = { id: 'c.1', pointer: '/more/0', line: 3, head: 'Head', text: 'Too long', at: 'now', version: 1 };
    const comment = { ...c, reply: '', lost: false };
    const replies = [json(comment), () => Promise.resolve(new Response(null, { status: 204 }))];
    const a = createAnswers({
      kept,
      client: server([json({ ...page(1), confirmed: true, commentable: 'yes', comments: [] })], (init, url) => {
        sent.push([init.method, url, init.body as string | undefined].join(' '));
        return (replies.shift() as () => Promise<Response>)();
      }),
    });
    await a.load('s');
    await a.comment('/more/0', 'Too long');
    expect(a.state.get().page).toMatchObject({ confirmed: true, comments: [comment] });
    await a.uncomment('c.1');
    expect(a.state.get().page).toMatchObject({ confirmed: true, comments: [] });
    expect(sent).toStrictEqual([
      `POST ${PAGES_API}/s/comments {"pointer":"/more/0","text":"Too long","version":1}`,
      `DELETE ${PAGES_API}/s/comments/c.1?version=1 `,
    ]);
  });

  it('reads what the server tells after a comment is written or taken away, not waited for', async () => {
    expect.assertions(2);
    testBoot();
    const comment = { id: 'c.1', pointer: '/a', line: 1, head: 'a', text: 'w', at: 'now', version: 1, reply: '' };
    const read = { ...page(1), read: 'read' as const, comments: [] };
    const replies = [json({ ...comment, lost: false }), () => Promise.resolve(new Response(null, { status: 204 }))];
    const a = createAnswers({
      kept,
      client: server([json(read), json({ ...read, read: 'changed', comments: [comment] }), json(read)], () =>
        (replies.shift() as () => Promise<Response>)(),
      ),
    });
    await a.load('s');
    await a.comment('/a', 'w');
    await vi.waitUntil(() => a.state.get().page?.read === 'changed');
    expect(a.state.get().page?.comments).toHaveLength(1);
    await a.uncomment('c.1');
    await vi.waitUntil(() => a.state.get().page?.read === 'read');
    expect(a.state.get().page?.comments).toHaveLength(0);
  });

  it('reads the newer version when a comment is refused as of an older one, and keeps the comments as they were', async () => {
    expect.assertions(2);
    testBoot();
    const a = createAnswers({
      kept,
      client: server([json({ ...page(1), comments: [] }), json({ ...page(2), comments: [] })], json('old', 409)),
    });
    await a.load('s');
    await expect(a.comment('/more/0', 'Too long')).resolves.toBe(false);
    expect([a.state.get().newer?.version, a.state.get().page?.comments]).toStrictEqual([2, []]);
  });

  it('reads the head of a place by its pointer, null for one the latest version has not', async () => {
    expect.assertions(2);
    testBoot();
    const urls: string[] = [];
    // The page read, then the two places
    const answersInTurn = [json(page(1)), json({ head: 'Head', line: 3 }), json('no', 404)];
    const api = (url: string) => {
      urls.push(url);
      return (answersInTurn.shift() as () => Promise<Response>)();
    };
    const a = createAnswers({ kept, client: { api } as unknown as Client });
    await a.load('s');
    expect([await a.place('/a b/#'), await a.place('/x')]).toStrictEqual([{ head: 'Head', line: 3 }, null]);
    expect(urls[1]).toBe(`${PAGES_API}/s/place?pointer=%2Fa%20b%2F%23`);
  });

  it('reads the answers again while a comment waits for its reply, and shows the reply once it comes', async () => {
    expect.assertions(2);
    testBoot();
    vi.useFakeTimers();
    const tab = testTab();
    let n = 0;
    const commented = (reply: string) => () => {
      n++;
      return json({
        ...page(1),
        questions: [],
        comments: [
          {
            id: 'c.1',
            pointer: '/a',
            line: 1,
            head: 'Head',
            text: 'Hm',
            at: 'now',
            version: 1,
            reply,
            lost: false,
          },
        ],
      })();
    };
    const a = createAnswers({
      kept,
      shown: () => tab.doc as unknown as Document,
      pollMs: 3000,
      client: server([commented(''), commented(''), commented('Done.')], json('', 500)),
    });
    await a.load('s');
    const stop = a.watch();
    await vi.advanceTimersByTimeAsync(6000);
    expect([n, a.state.get().page?.comments?.[0]?.reply, a.state.get().said]).toStrictEqual([
      3,
      'Done.',
      'ui_comment_reply_said:Head',
    ]);
    await vi.advanceTimersByTimeAsync(6000);
    stop();
    expect(n).toBe(3);
    vi.useRealTimers();
  });

  it('reads the answers again while a question asked back waits for its reply, and shows the reply once it comes', async () => {
    expect.assertions(3);
    testBoot();
    vi.useFakeTimers();
    const tab = testTab();
    let n = 0;
    const counted = (p: AnswerPage) => () => {
      n++;
      return json(p)();
    };
    const asking = (reply: string): AnswerPage => ({
      ...page(1),
      questions: [{ ...asked, query: { text: 'Why?', at: 'now', reply } }],
    });
    const a = createAnswers({
      kept,
      shown: () => tab.doc as unknown as Document,
      pollMs: 3000,
      client: server([json(asking('')), counted(asking('')), counted(asking('Because.'))], json('', 500)),
    });
    await a.load('s');
    const stop = a.watch();
    await vi.advanceTimersByTimeAsync(3000);
    expect([n, a.state.get().page?.questions[0]?.query?.reply, a.state.get().said]).toStrictEqual([1, '', '']);
    await vi.advanceTimersByTimeAsync(3000);
    expect([n, a.state.get().page?.questions[0]?.query?.reply, a.state.get().said]).toStrictEqual([
      2,
      'Because.',
      'ui_answer_reply_said:Q1',
    ]);
    await vi.advanceTimersByTimeAsync(6000);
    stop();
    expect(n).toBe(2);
    vi.useRealTimers();
  });

  it('takes no reply to a query other than the one shown, of other words or asked at another time', async () => {
    expect.assertions(1);
    testBoot();
    vi.useFakeTimers();
    const tab = testTab();
    const shown = { ...asked, query: { text: 'Why?', at: 'now', reply: '' } };
    const other = { ...asked, id: 'r', number: 2, query: { text: 'How?', at: 'now', reply: '' } };
    const replied: AnswerPage = {
      ...page(1),
      questions: [
        { ...shown, query: { text: 'Why?', at: 'later', reply: 'Because.' } },
        { ...other, query: { text: 'How so?', at: 'now', reply: 'So.' } },
      ],
    };
    const a = createAnswers({
      kept,
      shown: () => tab.doc as unknown as Document,
      pollMs: 3000,
      client: server([json({ ...page(1), questions: [shown, other] }), json(replied)], json('', 500)),
    });
    await a.load('s');
    const stop = a.watch();
    await vi.advanceTimersByTimeAsync(3000);
    stop();
    const { page: read, said } = a.state.get();
    expect([read?.questions[0]?.query?.reply, read?.questions[1]?.query?.reply, said]).toStrictEqual(['', '', '']);
    vi.useRealTimers();
  });

  it('reads the answers again while the user tells the agent, some answered and not read as they are', async () => {
    expect.assertions(3);
    testBoot();
    vi.useFakeTimers();
    const tab = testTab();
    let n = 0;
    const counted = (p: AnswerPage) => () => {
      n++;
      return json(p)();
    };
    const answered = {
      ...page(1),
      questions: [{ ...asked, answer: { picked: ['A'], text: '', at: 'now', version: 1, stale: false } }],
    };
    const a = createAnswers({
      kept,
      shown: () => tab.doc as unknown as Document,
      pollMs: 3000,
      client: server(
        [json(page(1)), counted({ ...answered, read: 'changed' }), counted({ ...answered, read: 'read' })],
        json('', 500),
      ),
    });
    await a.load('s');
    const stop = a.watch();
    await vi.advanceTimersByTimeAsync(3000);
    expect(n).toBe(0);
    a.state.set({ ...a.state.get(), page: answered });
    await vi.advanceTimersByTimeAsync(6000);
    expect([n, a.state.get().page?.read]).toStrictEqual([2, 'read']);
    await vi.advanceTimersByTimeAsync(6000);
    stop();
    expect(n).toBe(2);
    vi.useRealTimers();
  });

  it('reads nothing while the tab is hidden, and once as soon as it shows', async () => {
    expect.assertions(2);
    testBoot();
    vi.useFakeTimers();
    const tab = testTab();
    let n = 0;
    const confirmed = { ...page(1), confirmed: true, waitAnswers: true };
    const a = createAnswers({
      kept,
      shown: () => tab.doc as unknown as Document,
      pollMs: 3000,
      client: server(
        [
          json(confirmed),
          () => {
            n++;
            return json(confirmed)();
          },
        ],
        json('', 500),
      ),
    });
    await a.load('s');
    tab.doc.hidden = true;
    const stop = a.watch();
    await vi.advanceTimersByTimeAsync(9000);
    expect(n).toBe(0);
    tab.doc.hidden = false;
    tab.show();
    await vi.advanceTimersByTimeAsync(0);
    expect(n).toBe(1);
    stop();
    vi.useRealTimers();
  });

  it('reads once as the tab shows again though nothing is left to read, the setting changed meanwhile', async () => {
    expect.assertions(2);
    testBoot();
    vi.useFakeTimers();
    const tab = testTab();
    let n = 0;
    const read = {
      ...page(1),
      waitAnswers: false,
      read: 'read' as const,
      questions: [{ ...asked, answer: { picked: ['A'], text: '', at: 'now', version: 1, stale: false } }],
    };
    const a = createAnswers({
      kept,
      shown: () => tab.doc as unknown as Document,
      pollMs: 3000,
      client: server(
        [
          json(read),
          () => {
            n++;
            return json({ ...read, waitAnswers: true, read: '' })();
          },
        ],
        json('', 500),
      ),
    });
    await a.load('s');
    const stop = a.watch();
    await vi.advanceTimersByTimeAsync(9000);
    tab.show();
    await vi.advanceTimersByTimeAsync(0);
    expect([n, a.state.get().page?.waitAnswers]).toStrictEqual([1, true]);
    stop();
    vi.useRealTimers();
    expect(n).toBe(1);
  });

  it('keeps the read while the user tells the agent, from a write till the server tells it again', async () => {
    expect.assertions(2);
    testBoot();
    const kept1 = { picked: ['A'], text: '', at: 'now', version: 1, stale: false };
    const told = { ...page(1), waitAnswers: false, read: 'read' as const };
    let answerRead: (r: Response) => void = () => undefined;
    const a = createAnswers({
      kept,
      client: server([json(told), () => new Promise<Response>((ok) => (answerRead = ok))], json(kept1)),
    });
    await a.load('s');
    await a.pick('q', [0], '');
    const between = a.state.get().page?.read;
    answerRead(new Response(JSON.stringify({ ...told, read: 'changed' })));
    await vi.waitUntil(() => a.state.get().page?.read === 'changed');
    expect(between).toBe('read');
    expect(a.state.get().page?.read).toBe('changed');
  });

  it('takes the setting of waiting for answers from each read, so that a setting changed shows in the pane open', async () => {
    expect.assertions(1);
    testBoot();
    const kept1 = { picked: ['A'], text: '', at: 'now', version: 1, stale: false };
    const a = createAnswers({
      kept,
      client: server([json(page(1)), json({ ...page(1), waitAnswers: true })], json(kept1)),
    });
    await a.load('s');
    await a.pick('q', [0], '');
    await vi.waitUntil(() => a.state.get().page?.waitAnswers === true);
    expect(a.state.get().page?.waitAnswers).toBe(true);
  });

  it('reads the newer version once a write is refused as of an older one, shown once read again', async () => {
    expect.assertions(3);
    testBoot();
    const a = createAnswers({ kept, client: server([json(page(1)), json(page(2))], json('old', 409)) });
    await a.load('s');
    await expect(a.pick('q', [0], '')).resolves.toBe(false);
    expect([a.state.get().page?.version, a.state.get().newer?.version]).toStrictEqual([1, 2]);
    a.reread();
    expect([a.state.get().page?.version, a.state.get().newer]).toStrictEqual([2, null]);
  });

  it('drops a failing write of the page left meanwhile, and a read that goes through clears the failing before', async () => {
    expect.assertions(3);
    testBoot();
    const put = failing();
    const a = createAnswers({ kept, client: server([json(page(1)), json('down', 500), json(page(1))], put.write) });
    await a.load('s');
    const write = a.pick('q', [0], '');
    await a.load('t');
    expect(a.state.get().error).toBe(true);
    await a.load('t');
    expect([a.state.get().error, a.state.get().said]).toStrictEqual([false, '']);
    put.fail(new Error('gone'));
    await write;
    expect([a.state.get().slug, a.state.get().error]).toStrictEqual(['t', false]);
  });

  it('says a write refused, and nothing of one refused for a page left meanwhile', async () => {
    expect.assertions(2);
    testBoot();
    // The refusal's words come once said is called, as a slow body does
    let say: () => void = () => undefined;
    const body = new ReadableStream<Uint8Array>({
      start: (c) => {
        say = () => {
          c.enqueue(new TextEncoder().encode('bad pick'));
          c.close();
        };
      },
    });
    const put = () => Promise.resolve(new Response(body, { status: 400 }));
    const a = createAnswers({ kept, client: server([json(page(1))], json('bad pick', 400)) });
    await a.load('s');
    await a.pick('q', [0], '');
    expect([a.state.get().error, a.state.get().said]).toStrictEqual([true, 'ui_answer_failed:"bad pick"']);
    const b = createAnswers({ kept, client: server([json(page(1))], put) });
    await b.load('s');
    const write = b.pick('q', [0], '');
    // The write reads the refusal's words when the page is left
    await new Promise((next) => setTimeout(next, 0));
    await b.load('t');
    say();
    await write;
    expect([b.state.get().slug, b.state.get().error]).toStrictEqual(['t', false]);
  });

  it('closes the pane over the page for another page', async () => {
    expect.assertions(2);
    testBoot();
    const a = createAnswers({ kept, client: server([json(page(1))], json('', 500)) });
    await a.load('s');
    a.up.set(true);
    await a.load('s');
    expect(a.up.get()).toBe(true);
    await a.load('t');
    expect(a.up.get()).toBe(false);
  });
});

describe(askFirst, () => {
  // asking is a write and a question that log what they were asked, the question answered yes
  function asking(confirmed: boolean, read: '' | 'read' | 'changed', yes: boolean) {
    const log: string[] = [];
    const state = createStore<AnswersState>({
      slug: 's',
      page: { version: 1, confirmed, read, questions: [] },
      newer: null,
      said: '',
      error: false,
    });
    const ask = {
      ask: (slug: string) => {
        log.push(`asked of ${slug}`);
        return Promise.resolve(yes);
      },
    };
    const write = () => {
      log.push('written');
      return Promise.resolve(true);
    };
    return { log, run: () => askFirst({ state }, ask, write) };
  }

  it('asks before a write too once a comment was written after the agent read the answers confirmed', async () => {
    expect.assertions(1);
    const since = asking(true, 'changed', false);
    expect([await since.run(), since.log]).toStrictEqual([false, ['asked of s']]);
  });

  it('asks before a write once the agent read the answers confirmed, and writes nothing for no', async () => {
    expect.assertions(5);
    const no = asking(true, 'read', false);
    expect([await no.run(), no.log]).toStrictEqual([false, ['asked of s']]);
    const yes = asking(true, 'read', true);
    expect([await yes.run(), yes.log]).toStrictEqual([true, ['asked of s', 'written']]);
    const unread = asking(true, '', false);
    expect([await unread.run(), unread.log]).toStrictEqual([true, ['written']]);
    const unconfirmed = asking(false, '', false);
    const told = asking(false, 'read', false);
    expect([await told.run(), told.log]).toStrictEqual([true, ['written']]);
    expect([await unconfirmed.run(), unconfirmed.log]).toStrictEqual([true, ['written']]);
  });
});
