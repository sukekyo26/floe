import { describe, expect, it, vi } from 'vitest';

import { go, goInstead, reload, replaceHere } from '@/lib/url';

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

describe(go, () => {
  it('leaves the page by assign, in place by replace, and loads it again by reload', () => {
    expect.assertions(1);
    const calls: string[] = [];
    vi.stubGlobal('window', {
      location: {
        assign: (href: string) => calls.push(`assign ${href}`),
        replace: (href: string) => calls.push(`replace ${href}`),
        reload: () => calls.push('reload'),
      },
    });
    go('/a/x/');
    goInstead('/tasks?project=p&task=T');
    reload();
    expect(calls).toStrictEqual(['assign /a/x/', 'replace /tasks?project=p&task=T', 'reload']);
    vi.unstubAllGlobals();
  });
});
