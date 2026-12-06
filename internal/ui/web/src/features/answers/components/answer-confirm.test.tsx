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
  recommend: '',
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
  return renderToString(<AnswerConfirm page={p} slug="s" held={held} onConfirm={() => Promise.resolve(true)} />);
};
// shown is the state's name, the words at its end and under it, and whether the button and the box to tell are
const shown = (html: string) => {
  const keys = [...html.matchAll(/ui_answer_state_[a-z_]+|ui_wait_answers_tell_about/g)].map((m) => m[0]);
  return [keys.join(' '), html.includes('id="answers-confirm-button"'), html.includes('id="answers-changed"')];
};
const at = '2020-01-02T03:04:05Z';

describe(AnswerConfirm, () => {
  it('shows nothing once no question is left to answer', () => {
    expect.assertions(1);
    expect(draw(page({ questions: [question('c', { decided: 'One' })] }))).toBe('');
  });

  it('says the state of the answers in one line, the button once the server says every question is answered', () => {
    expect.assertions(2);
    const tell = { waitAnswers: false, answered: false };
    expect(
      [
        page({ answered: false }),
        page(),
        page({ confirmed: true, confirmedAt: at }),
        page({ confirmed: true, confirmedAt: at, read: 'read', readAt: at }),
        page({ ...tell }),
        page({ ...tell, read: 'read', readAt: at }),
        page({ ...tell, read: 'changed', readAt: at }),
      ].map((p) => shown(draw(p))),
    ).toStrictEqual([
      ['ui_answer_state_todo ui_answer_state_todo_about', false, false],
      ['ui_answer_state_ready ui_answer_state_ready_about', true, false],
      ['ui_answer_state_waiting ui_answer_state_confirmed_at', false, false],
      ['ui_answer_state_read', false, false],
      ['ui_answer_state_unread ui_wait_answers_tell_about', false, false],
      ['ui_answer_state_read', false, false],
      ['ui_answer_state_changed ui_answer_state_read_at ui_answer_state_tell', false, true],
    ]);
    expect(draw(page(), true)).toMatch(/<fieldset[^>]*disabled=""/);
  });

  it('tells, once the answers changed since the agent read them, what to tell it in bold, the page slug in it', () => {
    expect.assertions(1);
    expect(draw(page({ waitAnswers: false, read: 'changed', readAt: at }))).toMatch(
      /<strong id="answers-changed-say"[^>]*>ui_answer_unconfirm_say:s</,
    );
  });

  it('tells, while the user tells the agent and a question asked back waits for its reply, to ask it for the reply', () => {
    expect.assertions(3);
    const asking = (reply: string) => [question('a', { query: { text: 'Why?', at, reply } }), question('b')];
    const tell = { waitAnswers: false, answered: false };
    for (const p of [
      page({ ...tell, questions: asking('') }),
      page({ ...tell, questions: asking(''), read: 'changed' }),
    ])
      expect(draw(p)).toMatch(/<strong id="answers-query-say"[^>]*>ui_answer_query_say:s</);
    expect(
      [page({ ...tell, questions: asking('So.') }), page({ questions: asking(''), answered: false })].map((p) =>
        draw(p).includes('answers-query-say'),
      ),
    ).toStrictEqual([false, false]);
  });
});
