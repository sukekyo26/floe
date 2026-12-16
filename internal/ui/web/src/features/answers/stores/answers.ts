import { client as pageClient, getJSON, jsonRequest, refusal, send, type Client } from '@/lib/api-client';
import { local, session, type Kept } from '@/lib/storage';
import { createStore, type Store } from '@/lib/store';
import { t } from '@/lib/t';
import { createAsk, type Ask } from '@/stores/ask';
import { createKeptSide, type KeptSide } from '@/stores/kept-side';
import type { MessageKey } from '@/types/messages.gen';
import { POLL_MS } from '@/stores/pages';
import { PAGES_API } from '@/utils/page-urls';
import { messageOf } from '@/utils/errors';

// An answer as the server keeps it: the options picked in words, none for OK, and the words written, '' for none
export interface Answer {
  picked: string[];
  text: string;
  at: string;
  version: number;
  stale: boolean;
}

// What the reader asked back on a question in place of answering it (ask.Query): the agent's reply '' till it replies
export interface Query {
  text: string;
  at: string;
  reply: string;
}

// A question of the page's latest version (GET /api/pages/{slug}/answers, ask.Asked): options and recommended as
// written, shown the words the pane draws
export interface Question {
  id: string;
  number: number;
  question: string;
  options: string[];
  many: boolean;
  recommend: string;
  decided?: string;
  shown: { question: string; options: string[] };
  answer: Answer | null;
  // query is what the reader asked back on it, which it has in place of an answer; absent for none
  query?: Query | undefined;
}

// A reader's comment on a place of the page (ask.Comment): the place's pointer, its line and head as the server names
// it, the words, the version commented on, the agent's reply ('' till it replies), and whether the latest version has
// the place no more (lost). The server tells too whether the value changed since (stale), for agents alone
export interface Comment {
  id: string;
  pointer: string;
  line: number;
  head: string;
  text: string;
  at: string;
  version: number;
  reply: string;
  lost: boolean;
}

// Whether the page takes comments (ask.Page's Commentable): it does; it would once published again or rebuilt; it has
// too many places; it takes none
export type Commentable = 'yes' | 'redraw' | 'large' | 'no';

// A place of the page not commented on yet, as GET /api/pages/{slug}/place names it
export interface Place {
  head: string;
  line: number;
}

// The questions of a version, whether the reader confirmed their answers on it, and whether agents wait for answers,
// which shows the button to confirm by
export interface AnswerPage {
  version: number;
  confirmed: boolean;
  waitAnswers?: boolean;
  // answered: every question left to answer has an answer to it as it is, which the button to confirm by waits for
  answered?: boolean;
  // read is what the server tells of the agent's read of what the reader wrote (floe answers): read as it is, or
  // changed since, after either of which a change to an answer confirmed is asked first; '' for none
  read?: 'read' | 'changed' | '';
  // confirmedAt and readAt are when the answers were confirmed and read, absent while they are not
  confirmedAt?: string | undefined;
  readAt?: string | undefined;
  questions: Question[];
  // comments are the reader's comments, oldest first; commentable whether the page takes them. Left out, none and no
  comments?: Comment[];
  commentable?: Commentable;
}

// Which of the pane's tabs is shown: the questions or the comments
export type PaneTab = 'answers' | 'comments';

export interface AnswersState {
  // slug is the page read, '' for none
  slug: string;
  page: AnswerPage | null;
  // newer is the page read again after a write was refused as of an older version, shown once read again (reread)
  newer: AnswerPage | null;
  // said is the last write's words, read out (aria-live), error its failing
  said: string;
  error: boolean;
}

export interface Answers {
  state: Store<AnswersState>;
  // load reads the questions of slug and their answers, dropped when another slug is asked since
  load: (slug: string) => Promise<void>;
  // seen reads slug again when its page was served at another version than the one read
  seen: (slug: string, n: number) => Promise<void>;
  // pick answers id with the options of indexes picked (none for OK) and the words written; clear takes its answer away. Both are of the
  // version read, which the server refuses (409) once the page has a newer one: that one is read, to be shown by reread
  // A write to an answer takes the confirming away, as the server does
  pick: (id: string, picked: number[], text: string) => Promise<boolean>;
  clear: (id: string) => Promise<boolean>;
  // query asks back on id with the words written, in place of its answer; unquery takes it away. Both are written as
  // pick and clear are
  query: (id: string, text: string) => Promise<boolean>;
  unquery: (id: string) => Promise<boolean>;
  // confirm tells the agent the answers are given, on the version read, as pick and clear are
  confirm: () => Promise<boolean>;
  // comment keeps words on the place of pointer, uncomment takes comment id away: both of the version read, as pick
  // is, and neither takes the confirming away
  comment: (pointer: string, text: string) => Promise<boolean>;
  uncomment: (id: string) => Promise<boolean>;
  // place reads the head and line of the place of pointer on the page read, null for one the latest version has not
  place: (pointer: string) => Promise<Place | null>;
  // tab is the pane's tab shown, kept nowhere
  tab: Store<PaneTab>;
  // watch reads the answers again every pollMs, and as the tab shows again, while the agent is to read or reply, the
  // tab shows and no newer version waits: to see it do so. It returns what stops that
  watch: () => () => void;
  reread: () => void;
  // pane is the pane's width and whether it is open beside the page, kept in the browser (ui.md)
  pane: KeptSide;
  fold: (folded: boolean) => void;
  // up tells whether the pane is open over the page in a narrow window, kept nowhere and closed for another page
  up: Store<boolean>;
}

const empty: AnswersState = { slug: '', page: null, newer: null, said: '', error: false };
// The pane's width till dragged, and its bounds: the cards' row of buttons fits in the least, and the page keeps at least
// as much as the pane up to the most
export const PANE_WIDTH = 340;
export const PANE_MIN = 280;
export const paneMax = (innerWidth: number): number => Math.max(PANE_MIN, Math.min(640, Math.floor(innerWidth / 2)));
export const clampPane = (width: number, innerWidth: number): number =>
  Math.min(Math.max(Math.round(width), PANE_MIN), paneMax(innerWidth));

// A link to the page whole where the pane answers (AnswerButton's, CommentButton's) asks it open there, at its tab: the
// browser's tab keeps the pane's tab and the page's slug, taken once as the frame starts, so that a reload or a way back
// opens nothing
const OPEN_ON_ARRIVAL = 'answers.open';
export const keepOpen = (slug: string, tab: PaneTab, storage: Kept = session): void => {
  storage.write(OPEN_ON_ARRIVAL, `${tab} ${slug}`);
};
export const takeOpen = (slug: string, storage: Kept = session): PaneTab | null => {
  const kept = storage.read(OPEN_ON_ARRIVAL);
  storage.remove(OPEN_ON_ARRIVAL);
  for (const tab of ['answers', 'comments'] as const) if (kept === `${tab} ${slug}`) return tab;
  return null;
};

// open is the questions to answer: those not decided
export const open = (page: AnswerPage | null): Question[] => page?.questions.filter((q) => !q.decided) ?? [];

// paneTab is what the pane shows: what was chosen of a page with questions and comments, else the one it has
export const paneTab = (page: AnswerPage | null, chosen: PaneTab): PaneTab => {
  const able = page?.commentable;
  const commentable = able === 'yes' || able === 'redraw' || able === 'large';
  if (open(page).length === 0) return 'comments';
  return commentable ? chosen : 'answers';
};

// awaiting tells whether a question to answer was asked back on and waits for the agent's reply
export const awaiting = (questions: readonly Question[]): boolean => questions.some((q) => q.query?.reply === '');

// commentsOf is the page's comments, none for none
export const commentsOf = (page: AnswerPage | null): Comment[] => page?.comments ?? [];

// unreplied tells whether a comment waits for the agent's reply
export const unreplied = (comments: readonly Comment[]): boolean => comments.some((c) => c.reply === '');

// Standing is how what the reader wrote stands with the agent, the one state the pane's head says over the questions and
// the comments alike: todo, questions are left to answer or to ask back on, before which nothing is told; untold, the
// user is to tell the agent now; ready, the answers
// can be confirmed; waiting, confirmed and not read yet; replying, read, a reply to come; read, nothing to do
export interface Standing {
  readonly state: 'untold' | 'todo' | 'ready' | 'waiting' | 'replying' | 'read';
  // left is how many questions are left to answer: not decided, with no answer to them as they are, and not asked back
  // on with no reply yet
  readonly left: number;
  // reply is whether a question asked back or a comment waits for the agent's reply
  readonly reply: boolean;
}

// standing is the state of page, null for nothing to say: no question to answer and no comment. A page with a question
// to answer has its answers confirmed while agents wait for them; any other is one the user tells the agent of, as
// floe answers --wait ends at once on a page with no question to answer
export const standing = (page: AnswerPage): Standing | null => {
  const questions = open(page);
  const comments = commentsOf(page);
  if (questions.length === 0 && comments.length === 0) return null;
  const left = questions.filter((q) => (!q.answer || q.answer.stale) && q.query?.reply !== '').length;
  const reply = awaiting(questions) || unreplied(comments);
  const of = (state: Standing['state']): Standing => ({ state, left, reply });
  const read = page.read ?? '';
  if (page.waitAnswers === true && questions.length > 0) {
    if (page.confirmed) {
      if (read === 'changed') return of('untold');
      if (read === '') return of('waiting');
      return of(reply ? 'replying' : 'read');
    }
    if (left > 0) return of('todo');
    return of(awaiting(questions) ? 'replying' : 'ready');
  }
  // What the agent replied to it has read, though its read is not kept (of a version before)
  const written = reply || questions.some((q) => q.answer !== null);
  const untold = read === 'changed' || (read === '' && written);
  if (left > 0) return of('todo');
  if (untold) return of('untold');
  return of(reply ? 'replying' : 'read');
};

// agentNext tells whether the agent is the next to change what the pane shows of page: by reading, or by replying
const agentNext = (page: AnswerPage): boolean => {
  const at = standing(page);
  return at !== null && (at.reply || at.state === 'untold' || at.state === 'waiting');
};

// PLACE is the path, under a page's, that names a place not commented on yet
const PLACE = 'place';

// answered is the questions to answer that have an answer to the question as it is (none stale)
export const answered = (questions: readonly Question[]): number =>
  questions.filter((q) => q.answer && !q.answer.stale).length;

export function createAnswers({
  client = pageClient,
  kept = local,
  shown = () => document,
  pollMs = POLL_MS,
}: {
  client?: Client;
  kept?: Kept;
  // shown is the tab's document, whether it is hidden and when that changes
  shown?: () => Pick<Document, 'hidden' | 'addEventListener' | 'removeEventListener'>;
  pollMs?: number;
} = {}): Answers {
  const state = createStore<AnswersState>(empty);
  const pane = createKeptSide('floe.answersPane', PANE_WIDTH, { storage: kept });
  const up = createStore(false);
  const tab = createStore<PaneTab>('answers');
  let turn = 0;
  // looks counts the reads of what the server alone tells (answered, confirmed, read), and the writes, which change
  // it: a read is taken only when nothing was asked since
  let looks = 0;
  const base = (slug: string) => `${PAGES_API}/${encodeURIComponent(slug)}/answers`;

  const read = (slug: string): Promise<AnswerPage> => getJSON<AnswerPage>(client, base(slug));

  const load = async (slug: string) => {
    const asked = ++turn;
    if (state.get().slug !== slug) {
      state.set({ ...empty, slug });
      up.set(false);
      tab.set('answers');
    }
    if (slug === '') return;
    try {
      const page = await read(slug);
      if (asked === turn) state.set({ ...state.get(), page, newer: null, said: '', error: false });
    } catch (err) {
      if (asked === turn) state.set({ ...state.get(), said: t('ui_answer_read_failed', messageOf(err)), error: true });
    }
  };

  // write sends a write to path, under the page's answers; after makes the page of what the server answered, and
  // done its words, read out
  const write = async (
    path: string,
    init: RequestInit,
    failed: MessageKey,
    after: (page: AnswerPage, body: string) => { page: AnswerPage; done: string },
  ): Promise<boolean> => {
    const { slug, page } = state.get();
    if (!page) return false;
    const asked = turn;
    // A read under way when the write is sent may answer as of before it: it is dropped
    looks++;
    const sent = await send(client, `${PAGES_API}/${encodeURIComponent(slug)}/${path}`, init);
    if (asked !== turn) return false;
    if (sent.status === 409) {
      try {
        const newer = await read(slug);
        if (asked === turn) state.set({ ...state.get(), newer, said: '', error: false });
      } catch (err) {
        if (asked === turn)
          state.set({ ...state.get(), said: t('ui_answer_read_failed', messageOf(err)), error: true });
      }
      return false;
    }
    if (sent.words) {
      state.set({ ...state.get(), said: t(failed, sent.words), error: true });
      return false;
    }
    const body = sent.text;
    const now = state.get();
    if (!now.page || asked !== turn) return false;
    looks++;
    const { page: written, done } = after(now.page, body);
    state.set({ ...now, page: written, said: done, error: false });
    return true;
  };
  // look reads what the server alone tells of the answers: whether every question is answered, as the server counts it
  // for the confirming (the pane counts its own only for the bar), and whether they are confirmed and read by the agent. One overtaken by another read or a write, or of a
  // version since, or that fails, leaves them as they were
  const look = async () => {
    const { slug, page } = state.get();
    if (!page) return;
    const asked = turn;
    const mine = ++looks;
    try {
      const now = await read(slug);
      const at = state.get();
      if (asked === turn && mine === looks && at.page && now.version === at.page.version) {
        // A reply to a query as it is shown comes in, said once; anything else of the cards is the user's to write
        // LIMIT: a query written anew or taken away in another tab stays awaiting here, read again every pollMs, till
        // the pane reads the page anew. Take the server's query whole if that comes to mislead someone
        const replied: number[] = [];
        const questions = at.page.questions.map((q) => {
          const there = now.questions.find((n) => n.id === q.id)?.query;
          if (!q.query || there?.text !== q.query.text || there.at !== q.query.at) return q;
          if (q.query.reply === '' && there.reply !== '') replied.push(q.number);
          return { ...q, query: there };
        });
        // The comments are the server's: a reply to one shown waiting is said once
        const comments = commentsOf(now);
        const repliedTo = comments.filter(
          (c) => c.reply !== '' && commentsOf(at.page).some((was) => was.id === c.id && was.reply === ''),
        );
        state.set({
          ...at,
          said:
            replied.length > 0
              ? t('ui_answer_reply_said', replied.map((n) => `Q${String(n)}`).join(', '))
              : repliedTo.length > 0
                ? t('ui_comment_reply_said', repliedTo.map((c) => c.head).join(', '))
                : at.said,
          page: {
            ...at.page,
            answered: now.answered === true,
            waitAnswers: now.waitAnswers === true,
            confirmed: now.confirmed,
            confirmedAt: now.confirmedAt,
            read: now.read ?? '',
            readAt: now.readAt,
            questions,
            comments,
            ...(now.commentable === undefined ? {} : { commentable: now.commentable }),
          },
        });
      }
    } catch {
      // Said by the next read
    }
  };
  // settled reads, after an answer or a comment written, what the server tells of them, not waited for
  const settled = (written: boolean): boolean => {
    if (written) void look();
    return written;
  };
  // answerOf is the write of the answer to id, or of what is asked back on it, which takes the other away: the
  // confirming taken away, said in its place when there was one, and whether every question is answered unknown till
  // look reads it again, so that no button shows on a count gone
  const answerOf =
    (id: string, card: (body: string) => Pick<Question, 'answer' | 'query'>, saved: string) =>
    (page: AnswerPage, body: string) => ({
      page: {
        ...page,
        answered: false,
        confirmed: false,
        // While the user tells the agent, the read stays as it was till look reads it again, so that no state between
        // is said aloud
        read: page.waitAnswers === true ? ('' as const) : (page.read ?? ''),
        questions: page.questions.map((q) => (q.id === id ? { ...q, ...card(body) } : q)),
      },
      done: page.confirmed ? t('ui_answer_unconfirmed_said') : saved,
    });

  return {
    state,
    load,
    seen: async (slug, n) => {
      if (state.get().page?.version !== n) await load(slug);
    },
    pick: async (id, picked, text) => {
      const version = state.get().page?.version ?? 0;
      return settled(
        await write(
          `answers/${encodeURIComponent(id)}`,
          jsonRequest('PUT', { picked, text, version }),
          'ui_answer_failed',
          answerOf(id, (body) => ({ answer: JSON.parse(body) as Answer, query: undefined }), t('ui_answer_saved')),
        ),
      );
    },
    clear: async (id) => {
      const version = state.get().page?.version ?? 0;
      return settled(
        await write(
          `answers/${encodeURIComponent(id)}?version=${String(version)}`,
          { method: 'DELETE' },
          'ui_answer_failed',
          answerOf(id, () => ({ answer: null, query: undefined }), t('ui_answer_cleared')),
        ),
      );
    },
    query: async (id, text) => {
      const version = state.get().page?.version ?? 0;
      return settled(
        await write(
          `queries/${encodeURIComponent(id)}`,
          jsonRequest('PUT', { text, version }),
          'ui_answer_query_failed',
          answerOf(id, (body) => ({ answer: null, query: JSON.parse(body) as Query }), t('ui_answer_saved')),
        ),
      );
    },
    unquery: async (id) => {
      const version = state.get().page?.version ?? 0;
      return settled(
        await write(
          `queries/${encodeURIComponent(id)}?version=${String(version)}`,
          { method: 'DELETE' },
          'ui_answer_query_failed',
          answerOf(id, () => ({ answer: null, query: undefined }), t('ui_answer_cleared')),
        ),
      );
    },
    confirm: async () => {
      const version = state.get().page?.version ?? 0;
      return write(
        'confirmed',
        jsonRequest('PUT', { version }),
        'ui_answer_confirm_failed',
        // The time is this one's till the next read gives the server's
        (page) => ({
          page: { ...page, confirmed: true, confirmedAt: new Date().toISOString(), read: '', readAt: undefined },
          done: t('ui_answer_confirmed_said'),
        }),
      );
    },
    comment: async (pointer, text) => {
      const version = state.get().page?.version ?? 0;
      return settled(
        await write('comments', jsonRequest('POST', { pointer, text, version }), 'ui_comment_failed', (page, body) => ({
          page: { ...page, comments: [...commentsOf(page), JSON.parse(body) as Comment] },
          done: t('ui_answer_saved'),
        })),
      );
    },
    uncomment: async (id) => {
      const version = state.get().page?.version ?? 0;
      return settled(
        await write(
          `comments/${encodeURIComponent(id)}?version=${String(version)}`,
          { method: 'DELETE' },
          'ui_comment_failed',
          (page) => ({
            page: { ...page, comments: commentsOf(page).filter((c) => c.id !== id) },
            done: t('ui_comment_deleted'),
          }),
        ),
      );
    },
    place: async (pointer) => {
      const { slug } = state.get();
      const path = `${PAGES_API}/${encodeURIComponent(slug)}/${PLACE}?pointer=${encodeURIComponent(pointer)}`;
      const res = await client.api(path);
      if (res.status === 404) return null;
      if (!res.ok) throw new Error(await refusal(res));
      return (await res.json()) as Place;
    },
    tab,
    watch: () => {
      // poll reads the answers again while the agent is the next to change what the pane shows
      // LIMIT: a pane left open while the user tells the agent nothing reads on every pollMs till it is closed
      // A tab shown again reads once whatever it waits for: the setting may have changed in another tab meanwhile
      const poll = (always: boolean) => {
        const { page, newer } = state.get();
        const toRead = page !== null && (always || agentNext(page));
        if (!shown().hidden && toRead && newer === null) void look();
      };
      const back = () => {
        poll(true);
      };
      shown().addEventListener('visibilitychange', back);
      const timer = setInterval(() => {
        poll(false);
      }, pollMs);
      return () => {
        shown().removeEventListener('visibilitychange', back);
        clearInterval(timer);
      };
    },
    reread: () => {
      const now = state.get();
      if (now.newer) state.set({ ...now, page: now.newer, newer: null, said: '', error: false });
    },
    pane,
    up,
    fold: (to) => {
      pane.setOpen(!to);
      pane.keep();
    },
  };
}

// askFirst writes an answer of answers, asked by ask first while the answers are confirmed and the agent read them: no,
// and nothing is written
// LIMIT: read as the pane read it, which sees the agent's read up to pollMs late (watch), and one confirmed since in
// another tab not at all: an answer changed meanwhile is written unasked, and the pane shows it unconfirmed. Have the
// server tell the pane, or refuse a write of a read not seen, if that comes to mislead someone
export const askFirst = async (
  answers: Pick<Answers, 'state'>,
  ask: Pick<Ask<string>, 'ask'>,
  write: () => Promise<boolean>,
): Promise<boolean> => {
  const { page, slug } = answers.state.get();
  return page?.confirmed === true && (page.read ?? '') !== '' && !(await ask.ask(slug)) ? false : write();
};

// unconfirmAsk is the question asked, of the page's slug, before an answer is written or taken away while the answers
// are confirmed (UnconfirmDialog)
export const unconfirmAsk = createAsk<string>();

// answers is the frame's pane's; beside the strip's over the page beside the list
export const answers = createAnswers();
export const beside = createAnswers();
