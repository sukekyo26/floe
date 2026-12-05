import { renderToString } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { testBoot } from '@/components/test-boot';
import { AnswerCard, draft, TEXT_MAX } from '@/features/answers/components/answer-card';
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
    expect(one).toMatch(/type="radio"[^>]*\/><span id="answer-layout_other">ui_answer_other:/);
    expect(one).toMatch(/<textarea[^>]*id="answer-layout_text"[^>]*aria-labelledby="answer-layout_other"/);
    expect(card(question({ many: true })).match(/type="checkbox"/g)).toHaveLength(3);
  });

  it('chooses Other of an answer in words, the words in its box, the button not pressed till they change', () => {
    expect.assertions(3);
    const html = card(question({ answer: { picked: [], text: 'Black', at: '', version: 1, stale: false } }));
    expect(html.match(/checked=""/g)).toHaveLength(1);
    expect(html).toMatch(/type="radio"[^>]*checked=""[^>]*\/><span id="answer-layout_other">/);
    expect(html).toMatch(/<textarea[^>]*>Black<\/textarea>[^]*<button[^>]*disabled=""[^>]*>ui_answer_send:/);
  });

  it('asks a question of OK by the options OK and Other, neither picked at first, sent by Send', () => {
    expect.assertions(4);
    const ok = question({ options: [], shown: { question: 'Fine?', options: [] } });
    const fresh = card(ok);
    expect(fresh).toMatch(
      /type="radio"[^>]*\/><span[^>]*>ui_answer_ok:[^]*type="radio"[^>]*\/><span id="answer-layout_other">/,
    );
    expect(fresh).not.toContain('checked=""');
    expect(card({ ...ok, answer: { picked: [], text: '', at: '', version: 1, stale: false } })).toMatch(
      /type="radio"[^>]*checked=""[^>]*\/><span[^>]*>ui_answer_ok:/,
    );
    expect(card({ ...ok, answer: { picked: [], text: 'Wait', at: '', version: 1, stale: false } })).toMatch(
      /type="radio"[^>]*checked=""[^>]*\/><span id="answer-layout_other">[^]*>Wait<\/textarea>/,
    );
  });

  const stale = (picked: string[], text: string) =>
    card(question({ many: true, answer: { picked, text, at: '', version: 1, stale: true } }));

  it('tells an answer to the question as it was by what it held, in a note after the question that the card names', () => {
    expect.assertions(3);
    expect(stale(['Two'], '')).toMatch(
      /^<section [^>]*aria-describedby="answer-layout_stale"[^>]*><fieldset [^>]*aria-describedby="answer-layout_stale"[^]*<\/legend><div id="answer-layout_stale" data-testid="stale-note" role="note"[^>]*>[^]*ui_answer_stale:/,
    );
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

  it('gives no id twice to cards of a question and one named as its part, x and x-stale', () => {
    expect.assertions(1);
    const answer = { picked: [], text: 'Black', at: '', version: 1, stale: true };
    const ids = [question({ id: 'x', answer }), question({ id: 'x-stale', answer })]
      .map(card)
      .join('')
      .match(/ id="[^"]*"/g);
    expect(ids).toHaveLength(new Set(ids).size);
  });

  it('marks the option recommended, not one holding its words', () => {
    expect.assertions(1);
    const q = question({ options: ['One', 'One more'], shown: { question: 'Which?', options: ['One', 'One more'] } });
    expect(card({ ...q, recommended: 'One more' }).match(/ui_answer_recommended/g)).toHaveLength(1);
  });
});

describe(draft, () => {
  const none = { checks: null, words: null, other: null };

  it('counts the words as the server does, by code points, and holds Send past the most', () => {
    expect.assertions(4);
    const at = (n: number) => draft(question(), { ...none, words: '😀'.repeat(n), other: true });
    expect([at(TEXT_MAX).over, at(TEXT_MAX).changed]).toStrictEqual([false, true]);
    expect([at(TEXT_MAX + 1).count, at(TEXT_MAX + 1).over, at(TEXT_MAX + 1).changed]).toStrictEqual([
      TEXT_MAX + 1,
      true,
      false,
    ]);
    const shown = card(
      question({ answer: { picked: [], text: '😀'.repeat(TEXT_MAX), at: '', version: 1, stale: false } }),
    );
    expect(shown).not.toContain('ui_answer_text_over');
    expect(shown).toMatch(/<p id="answer-layout_over" aria-live="polite"[^>]*><\/p>/);
  });

  it('sends nothing for Other chosen with blanks alone, and the words trimmed', () => {
    expect.assertions(2);
    expect(draft(question(), { ...none, words: ' \n\t', other: true }).changed).toBe(false);
    expect(draft(question(), { ...none, words: '  Black\n', other: true })).toMatchObject({
      text: 'Black',
      changed: true,
    });
  });

  it('sends the checks and the words together with many, and none picked for a question of OK', () => {
    expect.assertions(2);
    expect(draft(question({ many: true }), { checks: [0, 1], words: 'Corners', other: true })).toMatchObject({
      picked: [0, 1],
      text: 'Corners',
      changed: true,
    });
    const ok = question({ options: [], shown: { question: 'Fine?', options: [] } });
    expect(draft(ok, { checks: [0], words: 'Wait', other: false })).toMatchObject({
      picked: [],
      text: '',
      changed: true,
    });
  });
});
