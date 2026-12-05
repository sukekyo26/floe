import { renderToString } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { testBoot } from '@/components/test-boot';
import { AnswerConfirm } from '@/features/answers/components/answer-confirm';
import type { AnswerPage, Question } from '@/features/answers/stores/answers';

const question = (id: string, change: Partial<Question> = {}): Question => ({
  id,
  number: 1,
  question: 'Which?',
  options: ['One', 'Two'],
  many: false,
  recommended: '',
  shown: { question: 'Which?', options: ['One', 'Two'] },
  answer: null,
  ...change,
});
const done = { picked: ['One'], text: '', at: 'now', version: 1, stale: false };
const page = (change: Partial<AnswerPage> = {}): AnswerPage => ({
  version: 1,
  confirmed: false,
  waitAnswers: true,
  answered: true,
  questions: [question('a', { answer: done }), question('b'), question('c', { decided: 'One' })],
  ...change,
});
const draw = (p: AnswerPage, held = false) => {
  testBoot();
  return renderToString(<AnswerConfirm page={p} held={held} onConfirm={() => Promise.resolve(true)} />);
};
// shown is the words drawn, and whether the button and the pill Confirmed are
const shown = (html: string) => [
  /ui_answer_[a-z_]+/.exec(html)?.[0],
  html.includes('id="answers-confirm-button"'),
  html.includes('ui_answer_confirmed:'),
];

describe(AnswerConfirm, () => {
  it('shows nothing once no question is left to answer', () => {
    expect.assertions(1);
    expect(draw(page({ questions: [question('c', { decided: 'One' })] }))).toBe('');
  });

  it('says where the answers go in one line for each state, the button once the server says every question is answered', () => {
    expect.assertions(5);
    expect(shown(draw(page({ waitAnswers: false })))).toStrictEqual(['ui_answer_kept', false, false]);
    expect(shown(draw(page({ answered: false })))).toStrictEqual(['ui_answer_confirm_none', false, false]);
    expect(shown(draw(page()))).toStrictEqual(['ui_answer_confirm_about', true, false]);
    expect([shown(draw(page({ confirmed: true }))), shown(draw(page({ confirmed: true, read: true })))]).toStrictEqual([
      ['ui_answer_confirmed_waiting', false, true],
      ['ui_answer_confirmed_read', false, true],
    ]);
    expect(draw(page(), true)).toMatch(/<fieldset[^>]*disabled=""/);
  });
});
