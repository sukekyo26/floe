import { describe, expect, it, vi } from 'vitest';

import { replaceHere } from '@/lib/url';

describe(replaceHere, () => {
  it("writes the URL in place, keeping the history's state", () => {
    expect.assertions(1);
    const state = { kept: 1 };
    const replaceState = vi.fn<(data: unknown, unused: string, url: string) => void>();
    vi.stubGlobal('window', { history: { state, replaceState } });
    replaceHere('/?view=new');
    expect(replaceState.mock.calls).toStrictEqual([[state, '', '/?view=new']]);
    vi.unstubAllGlobals();
  });
});
