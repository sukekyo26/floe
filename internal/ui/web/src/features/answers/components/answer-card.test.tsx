import { renderToString } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { testBoot } from '@/components/test-boot';
import { AnswerCard } from '@/features/answers/components/answer-card';
import type { Question } from '@/features/answers/stores/answers';

const question = (change: Partial<Question> = {}): Question => ({
  id: 'layout',
  number: 1,
  question: 'Which?',
  options: ['One', 'Two'],
  many: false,
  recommended: '',
  shown: { question: 'Which?', options: ['One', 'Two'] },
  answer: null,
  ...change,
});
const card = (q: Question) => {
  testBoot();
  return renderToString(
    <AnswerCard q={q} held={false} onPick={() => Promise.resolve(true)} onClear={() => Promise.resolve(true)} />,
  );
};

describe(AnswerCard, () => {
  it('draws the question and its options as text, never as HTML', () => {
    expect.assertions(3);
    const html = card(
      question({ shown: { question: '<img src=x onerror=alert(1)>', options: ['<b>One</b>', 'Two'] } }),
    );
    expect(html).not.toContain('<img');
    expect(html).not.toContain('<b>');
    expect(html).toContain('&lt;img src=x onerror=alert(1)&gt;');
  });

  it('checks the option answered, and none of an answer to the question as it was', () => {
    expect.assertions(3);
    const answered = card(question({ answer: { picked: ['Two'], at: '', version: 1, stale: false } }));
    expect(answered).toMatch(/type="radio"[^>]*name="ask-layout"[^>]*\/>[^]*type="radio"[^>]*checked=""/);
    const stale = card(question({ answer: { picked: ['Two'], at: '', version: 1, stale: true } }));
    expect(stale).not.toContain('checked=""');
    expect(stale).toContain('data-stale="true"');
  });

  it('marks the option recommended, not one holding its words', () => {
    expect.assertions(1);
    const q = question({ options: ['One', 'One more'], shown: { question: 'Which?', options: ['One', 'One more'] } });
    expect(card({ ...q, recommended: 'One more' }).match(/ui_answer_recommended/g)).toHaveLength(1);
  });
});
