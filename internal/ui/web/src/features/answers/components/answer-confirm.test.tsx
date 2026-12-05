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
  questions: [question('a', { answer: done }), question('b'), question('c', { decided: 'One' })],
  ...change,
});
const draw = (p: AnswerPage, held = false) => {
  testBoot();
  return renderToString(<AnswerConfirm page={p} held={held} onConfirm={() => Promise.resolve(true)} />);
};

describe(AnswerConfirm, () => {
  it('shows nothing unless agents wait for answers and a question is left to answer', () => {
    expect.assertions(1);
    expect([
      draw(page({ waitAnswers: false })),
      draw(page({ questions: [question('c', { decided: 'One' })] })),
    ]).toStrictEqual(['', '']);
  });

  it('asks for an answer before the button, which counts the questions answered, none stale or decided', () => {
    expect.assertions(3);
    const none = draw(page({ questions: [question('a', { answer: { ...done, stale: true } }), question('b')] }));
    expect([none.includes('ui_answer_confirm_none'), none.includes('answers-confirm-button')]).toStrictEqual([
      true,
      false,
    ]);
    const one = draw(page());
    expect([one.includes('ui_answer_confirm_count:1'), one.includes('id="answers-confirm-button"')]).toStrictEqual([
      true,
      true,
    ]);
    expect(draw(page(), true)).toMatch(/<fieldset[^>]*disabled=""/);
  });

  it('shows Confirmed in place of the button once confirmed', () => {
    expect.assertions(1);
    const html = draw(page({ confirmed: true }));
    expect([
      html.includes('ui_answer_confirmed:'),
      html.includes('ui_answer_confirmed_about'),
      html.includes('answers-confirm-button'),
      html.includes('data-confirmed="true"'),
    ]).toStrictEqual([true, true, false, true]);
  });
});
