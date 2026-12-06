import { describe, expect, it, vi } from 'vitest';

import { startFrame } from '@/app/start';
import type { Boot } from '@/config/boot';
import { testLocation } from '@/lib/test-location';

// tab: read and write the URL of this tab's window (testLocation), as the start does by default
function start(version: string, search: string, tab = false) {
  const replaced: string[] = [];
  let arrived = 0;
  const kept: unknown[] = [];
  startFrame({
    boot: () => ({ version }) as Boot,
    versions: {
      arrive: () => {
        arrived++;
      },
    },
    openPage: {
      diff: () => new URLSearchParams(search).has('diff'),
      frameAt: () => ({ slug: 'p', file: '', v: Number(version) || 0 }),
    },
    order: { keepAt: (at) => kept.push(at) },
    ...(tab ? {} : { href: () => `http://floe.test/a/p/${search}#part`, replace: (url: string) => replaced.push(url) }),
  });
  return { replaced, arrived, kept };
}

describe(startFrame, () => {
  it('takes what a move of versions carried, and keeps where the frame is for the rows that opened it, once', () => {
    expect.assertions(2);
    const started = start('2', '?v=2');
    expect(started.arrived).toBe(1);
    expect(started.kept).toStrictEqual([{ slug: 'p', file: '', v: 2 }]);
  });

  it('takes ?v= off the URL where the server read no other version: the latest or one gone', () => {
    expect.assertions(2);
    expect(start('0', '?v=3').replaced).toStrictEqual(['http://floe.test/a/p/#part']);
    expect(start('gone', '?v=9&file=x').replaced).toStrictEqual(['http://floe.test/a/p/?file=x#part']);
  });

  it('takes ?v= off the URL of the tab in place', () => {
    expect.assertions(1);
    const calls = testLocation('http://floe.test/a/p/?v=3#part');
    start('0', '?v=3', true);
    vi.unstubAllGlobals();
    expect(calls).toStrictEqual(['replaceState http://floe.test/a/p/#part']);
  });

  it('leaves the URL of an older version, of none asked, and of a diff', () => {
    expect.assertions(3);
    expect(start('2', '?v=2').replaced).toStrictEqual([]);
    expect(start('', '').replaced).toStrictEqual([]);
    expect(start('0', '?diff&v=1').replaced).toStrictEqual([]);
  });
});
