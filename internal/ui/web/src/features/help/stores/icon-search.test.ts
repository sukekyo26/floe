import { describe, expect, it } from 'vitest';

import type { IconsFound } from '@/features/help/api/help';
import { createIconSearch } from '@/features/help/stores/icon-search';

const found = (total: number): IconsFound => ({ total, icons: [] });

describe(createIconSearch, () => {
  it('sends nothing for no words', async () => {
    expect.assertions(2);
    const sent: string[] = [];
    const s = createIconSearch((set, words) => {
      sent.push(`${set} ${words}`);
      return Promise.resolve(found(1));
    });
    await s.ask('lucide', '  ');
    expect(sent).toStrictEqual([]);
    expect(s.state.get()).toStrictEqual({ kind: 'none' });
  });

  it('keeps the answer of the last ask, an earlier one answered after it dropped', async () => {
    expect.assertions(1);
    const answers: ((f: IconsFound) => void)[] = [];
    const s = createIconSearch(
      () =>
        new Promise((go) => {
          answers.push(go);
        }),
    );
    const first = s.ask('lucide', 'arrow');
    const second = s.ask('lucide', 'user');
    answers[1]?.(found(2));
    await second;
    answers[0]?.(found(9));
    await first;
    expect(s.state.get()).toStrictEqual({ kind: 'found', found: found(2) });
  });

  it('tells the words of a failure, a refusal or no answer', async () => {
    expect.assertions(1);
    const s = createIconSearch(() => Promise.reject(new Error('run floe icons fetch aws')));
    await s.ask('aws', 'lambda');
    expect(s.state.get()).toStrictEqual({ kind: 'failed', said: 'run floe icons fetch aws' });
  });

  it('drops the answer still to come of an ask before one of no words', async () => {
    expect.assertions(1);
    let answer: (f: IconsFound) => void = () => undefined;
    const s = createIconSearch(
      () =>
        new Promise((go) => {
          answer = go;
        }),
    );
    const first = s.ask('lucide', 'arrow');
    await s.ask('lucide', '');
    answer(found(3));
    await first;
    expect(s.state.get()).toStrictEqual({ kind: 'none' });
  });
});
