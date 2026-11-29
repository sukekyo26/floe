import { describe, expect, it } from 'vitest';

import { testBoot } from '@/components/test-boot';
import type { HelpRead } from '@/features/help/api/help';
import { createHelpLists } from '@/features/help/stores/help';

const read = (drawing: string): HelpRead => ({
  templates: [],
  parts: [],
  themes: [],
  icons: [],
  dirs: { templates: '', parts: '', themes: '' },
  samples: { drawing, theme: '' },
});

describe(createHelpLists, () => {
  it('shows the lists read before while it reads them again, and none once a read fails', async () => {
    expect.assertions(4);
    testBoot();
    let next: () => Promise<HelpRead> = () => Promise.resolve(read('a.1'));
    const lists = createHelpLists({ readHelp: () => next() });
    await lists.open();
    next = () => Promise.resolve(read('a.2'));
    const again = lists.open();
    // Reading again: the lists of the first read are still shown
    expect(lists.state.get().read?.samples.drawing).toBe('a.1');
    await again;
    expect(lists.state.get().read?.samples.drawing).toBe('a.2');
    next = () => Promise.reject(new Error('gone'));
    await lists.open();
    expect(lists.state.get().read).toBeNull();
    expect(lists.state.get().failed).not.toBe('');
  });
});
