import { describe, expect, it } from 'vitest';

import type { AnswerPage, AnswersState } from '@/features/answers/stores/answers';
import { createAskLink } from '@/features/answers/stores/ask-link';
import { createStore } from '@/lib/store';

const question = (id: string, decided?: string) => ({
  id,
  number: 1,
  question: id,
  options: ['A', 'B'],
  many: false,
  recommended: '',
  ...(decided ? { decided } : {}),
  shown: { question: id, options: ['A', 'B'] },
  answer: null,
});
const page = (version: number): AnswerPage => ({
  version,
  confirmed: false,
  questions: [question('a'), question('b', 'B'), question('c')],
});

// Answers whose reads wait until done is called, each reading the page at version then
function slowAnswers(version: () => number) {
  const state = createStore<AnswersState>({ slug: '', page: null, newer: null, said: '', error: false });
  const waiting: (() => void)[] = [];
  return {
    state,
    load: (slug: string) =>
      new Promise<void>((done) => {
        waiting.push(() => {
          state.set({ ...state.get(), slug, page: page(version()) });
          done();
        });
      }),
    done: async () => {
      for (const w of waiting.splice(0)) w();
      await Promise.resolve();
      await Promise.resolve();
    },
  };
}

describe(createAskLink, () => {
  it('names the questions to answer, none decided, to the page served at the version read', async () => {
    expect.assertions(2);
    const answers = slowAnswers(() => 2);
    const link = createAskLink(answers);
    const sent: object[] = [];
    link.served('s', { n: 2, at: '' }, (d) => sent.push(d), true);
    await answers.done();
    link.show('c');
    link.pane(true);
    expect(sent).toStrictEqual([{ askMarks: ['a', 'c'], askPane: false }, { askShow: 'c' }, { askPane: true }]);
    link.served('s', { n: 2, at: '' }, (d) => sent.push(d), false);
    link.show('c');
    expect(sent).toHaveLength(3);
  });

  it('tells a page served whether the pane is open, as told before it was served', async () => {
    expect.assertions(1);
    const answers = slowAnswers(() => 2);
    const link = createAskLink(answers);
    const sent: object[] = [];
    link.pane(true);
    link.served('s', { n: 2, at: '' }, (d) => sent.push(d), true);
    await answers.done();
    expect(sent).toStrictEqual([{ askMarks: ['a', 'c'], askPane: true }]);
  });

  it('tells nothing to a page served while the latest was read, nor to one left', async () => {
    expect.assertions(2);
    const answers = slowAnswers(() => 2);
    const link = createAskLink(answers);
    const latest: object[] = [];
    const older: object[] = [];
    link.served('s', { n: 2, at: '' }, (d) => latest.push(d), true);
    link.served('s', { n: 1, at: '' }, (d) => older.push(d), true);
    await answers.done();
    link.show('a');
    expect([latest, older]).toStrictEqual([[], []]);

    link.served('s', { n: 2, at: '' }, (d) => latest.push(d), true);
    await answers.done();
    link.left();
    link.show('a');
    expect(latest).toStrictEqual([{ askMarks: ['a', 'c'], askPane: false }]);
  });
});
