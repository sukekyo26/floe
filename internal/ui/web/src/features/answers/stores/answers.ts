import { client as pageClient, type Client } from '@/lib/api-client';
import { local, session, type Kept } from '@/lib/storage';
import { createStore, type Store } from '@/lib/store';
import { t } from '@/lib/t';
import { createKeptSide, type KeptSide } from '@/stores/kept-side';
import { PAGES_API } from '@/utils/page-urls';

// An answer as the server keeps it: the options picked in words, none for OK, and the words written, '' for none
export interface Answer {
  picked: string[];
  text: string;
  at: string;
  version: number;
  stale: boolean;
}

// A question of the page's latest version (GET /api/pages/{slug}/answers, ask.Asked): options and recommended as
// written, shown the words the pane draws
export interface Question {
  id: string;
  number: number;
  question: string;
  options: string[];
  many: boolean;
  recommended: string[];
  decided?: string;
  shown: { question: string; options: string[] };
  answer: Answer | null;
}

export interface AnswerPage {
  version: number;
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
  pick: (id: string, picked: number[], text: string) => Promise<boolean>;
  clear: (id: string) => Promise<boolean>;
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

// answered is the questions to answer that have an answer to the question as it is (none stale)
export const answered = (questions: readonly Question[]): number =>
  questions.filter((q) => q.answer && !q.answer.stale).length;

export function createAnswers({ client = pageClient, kept = local }: { client?: Client; kept?: Kept } = {}): Answers {
  const state = createStore<AnswersState>(empty);
  const pane = createKeptSide('floe.answersPane', PANE_WIDTH, { storage: kept });
  const up = createStore(false);
  let turn = 0;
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

  // write sends a write of id; after makes the question of what the server answered
  const write = async (
    id: string,
    init: RequestInit,
    query: string,
    done: string,
    after: (q: Question, body: string) => Question,
  ): Promise<boolean> => {
    const { slug, page } = state.get();
    if (!page) return false;
    const asked = turn;
    let res: Response;
    try {
      res = await client.api(`${base(slug)}/${encodeURIComponent(id)}${query}`, init);
    } catch (err) {
      if (asked === turn) state.set({ ...state.get(), said: t('ui_answer_failed', messageOf(err)), error: true });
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
      if (asked === turn) state.set({ ...state.get(), said: t('ui_answer_failed', words), error: true });
      return false;
    }
    const body = await res.text();
    const now = state.get();
    if (!now.page || asked !== turn) return false;
    const questions = now.page.questions.map((q) => (q.id === id ? after(q, body) : q));
    state.set({ ...now, page: { ...now.page, questions }, said: done, error: false });
    return true;
  };

  return {
    state,
    load,
    seen: async (slug, n) => {
      if (state.get().page?.version !== n) await load(slug);
    },
    pick: async (id, picked, text) => {
      const version = state.get().page?.version ?? 0;
      return write(
        id,
        {
          method: 'PUT',
          headers: { 'content-type': 'application/json' },
          body: JSON.stringify({ picked, text, version }),
        },
        '',
        t('ui_answer_saved'),
        (q, body) => ({ ...q, answer: JSON.parse(body) as Answer }),
      );
    },
    clear: async (id) => {
      const version = state.get().page?.version ?? 0;
      return write(id, { method: 'DELETE' }, `?version=${String(version)}`, t('ui_answer_cleared'), (q) => ({
        ...q,
        answer: null,
      }));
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

// answers is the frame's pane's; beside the strip's over the page beside the list
export const answers = createAnswers();
export const beside = createAnswers();
