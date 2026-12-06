import { renderToString } from 'react-dom/server';
import { describe, expect, it, vi } from 'vitest';

import { testBoot } from '@/components/test-boot';
import { AnswerCard, clear, draft, send, TEXT_MAX } from '@/features/answers/components/answer-card';
import type { Question } from '@/features/answers/stores/answers';

const question = (change: Partial<Question> = {}): Question => ({
  id: 'layout',
  number: 1,
  question: 'Which?',
  options: ['One', 'Two'],
  many: false,
  recommend: '',
  shown: { question: 'Which?', options: ['One', 'Two'] },
  answer: null,
  ...change,
});
const card = (q: Question) => {
  testBoot();
  return renderToString(
    <AnswerCard
      q={q}
      held={false}
      onPick={() => Promise.resolve(true)}
      onClear={() => Promise.resolve(true)}
      onQuery={() => Promise.resolve(true)}
      onUnquery={() => Promise.resolve(true)}
    />,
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

  it('puts Other after the options, a box under it named by it, of the kind of the options', () => {
    expect.assertions(4);
    const one = card(question());
    expect(one.match(/type="radio"/g)).toHaveLength(4);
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

  it('ends the options of one to pick with Ask back, a radio of the same ones, its box named by it', () => {
    expect.assertions(3);
    const one = card(question());
    expect(one.match(/type="radio"[^>]*name="ask-layout"/g)).toHaveLength(4);
    expect(one).toMatch(/type="radio"[^>]*\/><span id="answer-layout_ask">ui_answer_ask_back:/);
    expect(one).toMatch(/<textarea[^>]*id="answer-layout_query"[^>]*aria-labelledby="answer-layout_ask"/);
  });

  it('asks a question of many by Answer, over the options checked in a group of their own, or Ask back', () => {
    expect.assertions(3);
    const many = card(question({ many: true }));
    expect(many.match(/type="radio"[^>]*name="ask-layout_mode"/g)).toHaveLength(2);
    expect(many).toMatch(
      /<span id="answer-layout_give">ui_answer_give:[^]*<fieldset aria-labelledby="answer-layout_give"[^>]*>(?:(?!<\/fieldset>)[^])*type="checkbox"(?:(?!<\/fieldset>)[^])*type="checkbox"(?:(?!<\/fieldset>)[^])*type="checkbox"/,
    );
    expect(many).toMatch(/name="ask-layout_mode" checked=""[^]*ui_answer_give:/);
  });

  it('chooses Ask back of a question asked back, its words in its box, a pill of the reply awaited, and Clear', () => {
    expect.assertions(4);
    const html = card(question({ query: { text: 'What is it?', at: '', reply: '' } }));
    expect(html.match(/checked=""/g)).toHaveLength(1);
    expect(html).toMatch(/type="radio"[^>]*checked=""[^>]*\/><span id="answer-layout_ask">/);
    expect(html).toMatch(/data-query="waiting"[^]*ui_answer_query_waiting:[^]*>What is it\?<\/textarea>/);
    expect(html).toMatch(/ui_answer_clear:/);
  });

  it('shows the reply under the words asked back, as text, and a pill of it', () => {
    expect.assertions(3);
    const html = card(question({ query: { text: 'What is it?', at: '', reply: '<b>A class</b>' } }));
    expect(html).toContain('ui_answer_query_replied:');
    expect(html).toMatch(/id="answer-layout_reply"[^]*ui_answer_reply:[^]*&lt;b&gt;A class&lt;\/b&gt;/);
    expect(card(question({ query: { text: 'What is it?', at: '', reply: '' } }))).not.toContain('answer-layout_reply');
  });

  it('dims the options of many while Ask back is chosen, and not while Answer is', () => {
    expect.assertions(2);
    const group = /<fieldset aria-labelledby="answer-layout_give" class="([^"]*)"/;
    const asking = card(question({ many: true, query: { text: 'Which?', at: '', reply: '' } }));
    const answering = card(
      question({ many: true, answer: { picked: ['One'], text: '', at: '', version: 1, stale: false } }),
    );
    expect(group.exec(asking)?.[1]).toContain('opacity-50');
    expect(group.exec(answering)?.[1]).not.toContain('opacity-50');
  });

  it('marks the option recommended, not one holding its words', () => {
    expect.assertions(1);
    const q = question({ options: ['One', 'One more'], shown: { question: 'Which?', options: ['One', 'One more'] } });
    expect(card({ ...q, recommend: 'One more' }).match(/ui_answer_recommended/g)).toHaveLength(1);
  });
});

describe(draft, () => {
  const none = { checks: null, words: null, other: null, asking: null, query: null };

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

  it('sends the words asked back, trimmed, while Ask back is chosen, and the answer once it is not', () => {
    expect.assertions(5);
    const asked = question({ query: { text: 'Why?', at: '', reply: 'So.' } });
    expect(draft(question(), { ...none, asking: true, query: '  Why?\n' })).toMatchObject({
      asking: true,
      queryText: 'Why?',
      changed: true,
    });
    expect(draft(asked, none)).toMatchObject({ asking: true, changed: false });
    expect(draft(asked, { ...none, query: ' \n' }).changed).toBe(false);
    expect(draft(question(), { ...none, asking: true, query: 'x'.repeat(TEXT_MAX + 1) })).toMatchObject({
      queryOver: true,
      changed: false,
    });
    expect(draft(asked, { ...none, checks: [0], other: false, asking: false })).toMatchObject({
      asking: false,
      picked: [0],
      changed: true,
    });
  });

  it('dims the words of Other not sent, but not in the group of many, dimmed whole while Ask back is chosen', () => {
    expect.assertions(4);
    const words = { ...none, words: 'Black', other: true };
    expect(draft(question(), words).otherDim).toBe(false);
    expect(draft(question(), { ...words, other: false }).otherDim).toBe(true);
    expect(draft(question(), { ...words, asking: true }).otherDim).toBe(true);
    expect(draft(question({ many: true }), { ...words, asking: true }).otherDim).toBe(false);
  });

  it('sends the checks and the words together with many, and none picked for a question of OK', () => {
    expect.assertions(2);
    expect(draft(question({ many: true }), { ...none, checks: [0, 1], words: 'Corners', other: true })).toMatchObject({
      picked: [0, 1],
      text: 'Corners',
      changed: true,
    });
    const ok = question({ options: [], shown: { question: 'Fine?', options: [] } });
    expect(draft(ok, { ...none, checks: [0], words: 'Wait', other: false })).toMatchObject({
      picked: [],
      text: '',
      changed: true,
    });
  });
});

describe(send, () => {
  it('sends the words asked back alone while Ask back is chosen, the checks of many left, and the answer else', async () => {
    expect.assertions(4);
    const on = {
      pick: vi.fn<(picked: number[], text: string) => Promise<boolean>>(() => Promise.resolve(true)),
      query: vi.fn<(text: string) => Promise<boolean>>(() => Promise.resolve(true)),
    };
    const many = question({ many: true });
    await send(draft(many, { checks: [0, 1], words: 'Corners', other: true, asking: true, query: ' Which? ' }), on);
    expect(on.query.mock.calls).toStrictEqual([['Which?']]);
    expect(on.pick).not.toHaveBeenCalled();
    await send(draft(many, { checks: [0, 1], words: 'Corners', other: true, asking: false, query: 'Which?' }), on);
    expect(on.pick.mock.calls).toStrictEqual([[[0, 1], 'Corners']]);
    expect(on.query).toHaveBeenCalledTimes(1);
  });
});

describe(clear, () => {
  it('takes away what was asked back by its own path, and else the answer', async () => {
    expect.assertions(2);
    const on = {
      clear: vi.fn<() => Promise<boolean>>(() => Promise.resolve(true)),
      unquery: vi.fn<() => Promise<boolean>>(() => Promise.resolve(true)),
    };
    await clear(question({ query: { text: 'Why?', at: '', reply: '' } }), on);
    expect([on.unquery.mock.calls.length, on.clear.mock.calls.length]).toStrictEqual([1, 0]);
    await clear(question({ answer: { picked: ['One'], text: '', at: '', version: 1, stale: false } }), on);
    expect([on.unquery.mock.calls.length, on.clear.mock.calls.length]).toStrictEqual([1, 1]);
  });
});
