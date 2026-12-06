import { client as pageClient, type Client } from '@/lib/api-client';
import { local, session, type Kept } from '@/lib/storage';
import { createStore, type Store } from '@/lib/store';
import { t } from '@/lib/t';
import { createAsk, type Ask } from '@/stores/ask';
import { createKeptSide, type KeptSide } from '@/stores/kept-side';
import type { MessageKey } from '@/types/messages.gen';
import { POLL_MS } from '@/stores/pages';
import { PAGES_API } from '@/utils/page-urls';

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

// The questions of a version, whether the reader confirmed their answers on it, and whether agents wait for answers,
// which shows the button to confirm by
export interface AnswerPage {
  version: number;
  confirmed: boolean;
  waitAnswers?: boolean;
  // answered: every question left to answer has an answer to it as it is, which the button to confirm by waits for
  answered?: boolean;
  // read is what the server tells of the agent's read of the answers (floe answers): read as they are, after which a
  // change to one confirmed is asked first, or changed since, while the user tells the agent; '' for none
  read?: 'read' | 'changed' | '';
  // confirmedAt and readAt are when the answers were confirmed and read, absent while they are not
  confirmedAt?: string | undefined;
  readAt?: string | undefined;
  questions: Question[];
}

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
  // watch reads the answers again every pollMs, and as the tab shows again, while they are confirmed and not read by
  // the agent, the tab shows and no newer version waits: to see the agent read them. It returns what stops that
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

// A link to the page whole where the pane answers (AnswerButton's) asks it open there: the tab keeps the page's slug,
// taken once as the frame starts, so that a reload or a way back opens nothing
const OPEN_ON_ARRIVAL = 'answers.open';
export const keepOpen = (slug: string, storage: Kept = session): void => {
  storage.write(OPEN_ON_ARRIVAL, slug);
};
export const takeOpen = (slug: string, storage: Kept = session): boolean => {
  const kept = storage.read(OPEN_ON_ARRIVAL);
  storage.remove(OPEN_ON_ARRIVAL);
  return kept === slug;
};

// open is the questions to answer: those not decided
export const open = (page: AnswerPage | null): Question[] => page?.questions.filter((q) => !q.decided) ?? [];

// awaiting tells whether a question to answer was asked back on and waits for the agent's reply
export const awaiting = (questions: readonly Question[]): boolean => questions.some((q) => q.query?.reply === '');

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
  let turn = 0;
  // looks counts the reads of what the server alone tells (answered, confirmed, read), and the writes, which change
  // it: a read is taken only when nothing was asked since
  let looks = 0;
  const base = (slug: string) => `${PAGES_API}/${encodeURIComponent(slug)}/answers`;

  const read = async (slug: string): Promise<AnswerPage> => {
    const res = await client.api(base(slug));
    if (!res.ok) throw new Error(await res.text());
    return (await res.json()) as AnswerPage;
  };

  const load = async (slug: string) => {
    const asked = ++turn;
    if (state.get().slug !== slug) {
      state.set({ ...empty, slug });
      up.set(false);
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
    let res: Response;
    try {
      res = await client.api(`${PAGES_API}/${encodeURIComponent(slug)}/${path}`, init);
    } catch (err) {
      if (asked === turn) state.set({ ...state.get(), said: t(failed, messageOf(err)), error: true });
      return false;
    }
    if (asked !== turn) return false;
    if (res.status === 409) {
      try {
        const newer = await read(slug);
        if (asked === turn) state.set({ ...state.get(), newer, said: '', error: false });
      } catch (err) {
        if (asked === turn)
          state.set({ ...state.get(), said: t('ui_answer_read_failed', messageOf(err)), error: true });
      }
      return false;
    }
    if (!res.ok) {
      const words = await res.text();
      if (asked === turn) state.set({ ...state.get(), said: t(failed, words), error: true });
      return false;
    }
    const body = await res.text();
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
        state.set({
          ...at,
          said:
            replied.length > 0 ? t('ui_answer_reply_said', replied.map((n) => `Q${String(n)}`).join(', ')) : at.said,
          page: {
            ...at.page,
            answered: now.answered === true,
            waitAnswers: now.waitAnswers === true,
            confirmed: now.confirmed,
            confirmedAt: now.confirmedAt,
            read: now.read ?? '',
            readAt: now.readAt,
            questions,
          },
        });
      }
    } catch {
      // Said by the next read
    }
  };
  // settled reads, after an answer written, what the server tells of the answers, not waited for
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
          {
            method: 'PUT',
            headers: { 'content-type': 'application/json' },
            body: JSON.stringify({ picked, text, version }),
          },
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
          {
            method: 'PUT',
            headers: { 'content-type': 'application/json' },
            body: JSON.stringify({ text, version }),
          },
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
        { method: 'PUT', headers: { 'content-type': 'application/json' }, body: JSON.stringify({ version }) },
        'ui_answer_confirm_failed',
        // The time is this one's till the next read gives the server's
        (page) => ({
          page: { ...page, confirmed: true, confirmedAt: new Date().toISOString(), read: '', readAt: undefined },
          done: t('ui_answer_confirmed_said'),
        }),
      );
    },
    watch: () => {
      // poll reads the answers again while the agent is to read them: some answered, not read as they are, and, while
      // it waits for them, confirmed; and while a question asked back waits for its reply
      // LIMIT: a pane left open while the user tells the agent nothing reads on every pollMs till it is closed
      // A tab shown again reads once whatever it waits for: the setting may have changed in another tab meanwhile
      const poll = (always: boolean) => {
        const { page, newer } = state.get();
        const toRead =
          page !== null &&
          (always ||
            awaiting(open(page)) ||
            (page.read !== 'read' &&
              (page.waitAnswers === true ? page.confirmed : page.questions.some((q) => q.answer !== null))));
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

const messageOf = (err: unknown) => (err instanceof Error ? err.message : String(err));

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
  return page?.confirmed === true && page.read === 'read' && !(await ask.ask(slug)) ? false : write();
};

// unconfirmAsk is the question asked, of the page's slug, before an answer is written or taken away while the answers
// are confirmed (UnconfirmDialog)
export const unconfirmAsk = createAsk<string>();

// answers is the frame's pane's; beside the strip's over the page beside the list
export const answers = createAnswers();
export const beside = createAnswers();
