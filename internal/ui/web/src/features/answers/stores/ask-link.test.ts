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
  recommend: '',
  ...(decided ? { decided } : {}),
  shown: { question: id, options: ['A', 'B'] },
  answer: null,
});
const page = (version: number, commentable: AnswerPage['commentable'] = 'no'): AnswerPage => ({
  version,
  confirmed: false,
  questions: [question('a'), question('b', 'B'), question('c')],
  commentable,
});

// Answers whose reads wait until done is called, each reading the page at version then, taking comments as able says
function slowAnswers(version: () => number, able: () => AnswerPage['commentable'] = () => 'no') {
  const state = createStore<AnswersState>({ slug: '', page: null, newer: null, said: '', error: false });
  const waiting: (() => void)[] = [];
  return {
    state,
    load: (slug: string) =>
      new Promise<void>((done) => {
        waiting.push(() => {
          state.set({ ...state.get(), slug, page: page(version(), able()) });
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

  it('tells the choosing and the places to a page served that takes comments alone', async () => {
    expect.assertions(3);
    let able: AnswerPage['commentable'] = 'yes';
    const answers = slowAnswers(
      () => 2,
      () => able,
    );
    const link = createAskLink(answers);
    const sent: object[] = [];
    link.choose(true);
    link.served('s', { n: 2, at: '' }, (d) => sent.push(d), true);
    await answers.done();
    link.pick('/a');
    link.showPlace('/a');
    link.choose(false);
    expect(sent.slice(1)).toStrictEqual([
      { commentMarks: true, commentPicked: null },
      { commentPicked: '/a' },
      { commentShow: '/a' },
      { commentMarks: false },
    ]);
    // Left, and a page served that takes none: nothing more of comments
    link.left();
    link.showPlace('/a');
    able = 'redraw';
    answers.state.set({ ...answers.state.get(), slug: '' });
    link.served('s', { n: 2, at: '' }, (d) => sent.push(d), true);
    await answers.done();
    link.choose(true);
    link.showPlace('/a');
    expect(sent.slice(5)).toStrictEqual([{ askMarks: ['a', 'c'], askPane: false }]);
    // Served at an older version than the one read: nothing at all
    link.served('s', { n: 1, at: '' }, (d) => sent.push(d), true);
    await answers.done();
    link.showPlace('/a');
    expect(sent).toHaveLength(6);
  });

  it('sends a show pressed while the page served is read once it is, and drops one pressed before', async () => {
    expect.assertions(2);
    const answers = slowAnswers(
      () => 2,
      () => 'yes',
    );
    const link = createAskLink(answers);
    const sent: object[] = [];
    link.showPlace('/gone');
    link.served('s', { n: 2, at: '' }, (d) => sent.push(d), true);
    link.showPlace('/a');
    await answers.done();
    expect(sent.at(-1)).toStrictEqual({ commentShow: '/a' });
    // A read that ends at another version drops it
    link.served('s', { n: 1, at: '' }, (d) => sent.push(d), true);
    link.show('a');
    await answers.done();
    expect(sent).toHaveLength(3);
  });
});
