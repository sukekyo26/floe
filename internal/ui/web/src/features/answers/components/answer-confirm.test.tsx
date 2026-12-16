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
// shown is the state's name and the words at its end and under it, whether the button is, and where the words to tell
// the agent are: in the box, under the line, or nowhere
const shown = (html: string) => {
  const keys = [...html.matchAll(/ui_answer_state_([a-z_]+)/g)].map((m) => m[1]);
  const say = html.indexOf('id="answers-say"');
  const box = html.indexOf('id="answers-tell"');
  return [
    keys.join(' '),
    html.includes('id="answers-confirm-button"') ? 'button' : '',
    say < 0 ? '' : box < 0 ? 'under' : 'box',
  ];
};
const at = '2020-01-02T03:04:05Z';

const done1 = question('a', { answer: done });
const asking = question('b', { query: { text: 'Why?', at, reply: '' } });

describe(AnswerConfirm, () => {
  it('shows nothing once no question is left to answer and there is no comment', () => {
    expect.assertions(1);
    expect(draw(page({ questions: [question('c', { decided: 'One', answer: done })] }))).toBe('');
  });

  it('says, while agents wait, the state in one line, the button once the server says every question is answered', () => {
    expect.assertions(2);
    const confirmed = { questions: [done1], confirmed: true, confirmedAt: at };
    expect(
      [
        page(),
        page({ questions: [done1, asking, question('d')] }),
        page({ questions: [done1, asking] }),
        page({ questions: [done1] }),
        page({ questions: [done1], answered: false }),
        page(confirmed),
        page({ ...confirmed, read: 'read', readAt: at }),
        page({ ...confirmed, questions: [done1, asking], read: 'read', readAt: at }),
        page({ ...confirmed, read: 'changed', readAt: at }),
      ].map((p) => shown(draw(p))),
    ).toStrictEqual([
      ['todo todo_about', '', ''],
      ['todo todo_about', '', ''],
      ['replying reply_tell', '', 'under'],
      ['ready ready_about', 'button', ''],
      ['ready ready_about', '', ''],
      ['waiting confirmed_at waiting_tell', '', 'under'],
      ['read read_about', '', ''],
      ['replying read_at read_about', '', ''],
      ['untold tell', '', 'box'],
    ]);
    expect(draw(page(), true)).toMatch(/<fieldset[^>]*disabled=""/);
  });

  it('says, while the user tells the agent, the words to tell it once every question is answered or asked back on', () => {
    expect.assertions(2);
    const tell = { waitAnswers: false, answered: false };
    const pages = [
      page(tell),
      page({ ...tell, questions: [done1] }),
      page({ ...tell, questions: [question('d'), asking] }),
      page({ ...tell, questions: [done1, asking] }),
      page({ ...tell, questions: [done1, asking], read: 'read', readAt: at }),
      page({ ...tell, questions: [done1], read: 'read', readAt: at }),
    ].map((p) => draw(p));
    expect(pages.map(shown)).toStrictEqual([
      ['todo todo_tell', '', ''],
      ['untold tell', '', 'box'],
      ['todo todo_tell', '', ''],
      ['untold tell', '', 'box'],
      ['replying read_at read_about', '', ''],
      ['read read_about', '', ''],
    ]);
    expect(pages[1]).toMatch(/<strong id="answers-say"[^>]*>ui_answer_say:s</);
  });
});
