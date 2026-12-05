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
  recommended: [],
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
    const answered = card(question({ answer: { picked: ['Two'], text: '', at: '', version: 1, stale: false } }));
    expect(answered).toMatch(/type="radio"[^>]*name="ask-layout"[^>]*\/>[^]*type="radio"[^>]*checked=""/);
    const stale = card(question({ answer: { picked: ['Two'], text: '', at: '', version: 1, stale: true } }));
    expect(stale).not.toContain('checked=""');
    expect(stale).toContain('data-stale="true"');
  });

  it('ends the options with Other, a box under it named by it, of the kind of the options', () => {
    expect.assertions(4);
    const one = card(question());
    expect(one.match(/type="radio"/g)).toHaveLength(3);
    expect(one).toMatch(/type="radio"[^>]*\/><span id="answer-layout-other">ui_answer_other:/);
    expect(one).toMatch(/<textarea[^>]*id="answer-layout-text"[^>]*aria-labelledby="answer-layout-other"/);
    expect(card(question({ many: true })).match(/type="checkbox"/g)).toHaveLength(3);
  });

  it('chooses Other of an answer in words, the words in its box, the button not pressed till they change', () => {
    expect.assertions(3);
    const html = card(question({ answer: { picked: [], text: 'Black', at: '', version: 1, stale: false } }));
    expect(html.match(/checked=""/g)).toHaveLength(1);
    expect(html).toMatch(/type="radio"[^>]*checked=""[^>]*\/><span id="answer-layout-other">/);
    expect(html).toMatch(/<textarea[^>]*>Black<\/textarea>[^]*<button[^>]*disabled=""[^>]*>ui_answer_send:/);
  });

  it('asks a question of OK by OK, or by Send once words are written in place of it', () => {
    expect.assertions(4);
    const ok = question({ options: [], shown: { question: 'Fine?', options: [] } });
    const fresh = card(ok);
    expect(fresh).not.toContain('type="radio"');
    expect(fresh).toMatch(/id="answer-layout-other"[^>]*>ui_answer_other_ok:[^<]*<!-- --> <small[^>]*>ui_optional/);
    expect(fresh).toMatch(/<button[^>]*>ui_answer_ok:/);
    expect(card({ ...ok, answer: { picked: [], text: 'Wait', at: '', version: 1, stale: false } })).toMatch(
      /<textarea[^>]*>Wait<\/textarea>[^]*<button[^>]*disabled=""[^>]*>ui_answer_send:/,
    );
  });

  const stale = (picked: string[], text: string) =>
    card(question({ many: true, answer: { picked, text, at: '', version: 1, stale: true } }));

  it('tells an answer to the question as it was by what it held', () => {
    expect.assertions(3);
    expect(stale(['Two'], '')).toContain('ui_answer_stale:');
    expect(stale([], '')).toContain('ui_answer_stale_ok:');
    expect(stale([], 'Black')).toContain('ui_answer_stale_text:');
  });

  it('tells the words of an answer to the question as it was under it, and leaves the box empty', () => {
    expect.assertions(3);
    const both = stale(['Two'], 'Black');
    expect(both).toContain('ui_answer_stale_both:');
    expect(both).toMatch(/whitespace-pre-wrap[^>]*>Black</);
    expect(both).toMatch(/<textarea[^>]*><\/textarea>/);
  });

  it('marks the options recommended', () => {
    expect.assertions(1);
    expect(card(question({ recommended: ['Two'] })).match(/ui_answer_recommended/g)).toHaveLength(1);
  });
});
