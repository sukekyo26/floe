import { describe, expect, it } from 'vitest';

import { createKeptRead } from '@/lib/kept-read';

describe(createKeptRead, () => {
  it('keeps the last answer while it reads again, this opening’s alone as read, and drops both once a read fails', async () => {
    expect.assertions(4);
    let next: () => Promise<string> = () => Promise.resolve('a');
    const r = createKeptRead(
      () => next(),
      (why) => `failed:${why}`,
    );
    await r.open();
    next = () => Promise.resolve('b');
    const again = r.open();
    expect([r.state.get().read, r.state.get().kept]).toStrictEqual([null, 'a']);
    await again;
    expect([r.state.get().read, r.state.get().kept]).toStrictEqual(['b', 'b']);
    next = () => Promise.reject(new Error('gone'));
    await r.open();
    expect([r.state.get().read, r.state.get().kept, r.state.get().failed]).toStrictEqual([null, null, 'failed:gone']);
    next = () => Promise.resolve('c');
    await r.open();
    expect([r.state.get().read, r.state.get().kept, r.state.get().failed]).toStrictEqual(['c', 'c', '']);
  });

  it('drops the answer and the failure of an opening gone since', async () => {
    expect.assertions(2);
    const late = Promise.withResolvers<string>();
    const fails = Promise.withResolvers<string>();
    const answers = (function* answer() {
      yield late.promise;
      yield Promise.resolve('second');
      yield fails.promise;
      for (;;) yield Promise.resolve('third');
    })();
    const r = createKeptRead(
      () => answers.next().value,
      (why) => why,
    );
    const first = r.open();
    await r.open();
    late.resolve('first');
    await first;
    expect(r.state.get().kept).toBe('second');
    const failing = r.open();
    await r.open();
    fails.reject(new Error('lost'));
    await failing;
    expect([r.state.get().kept, r.state.get().failed]).toStrictEqual(['third', '']);
  });
});
