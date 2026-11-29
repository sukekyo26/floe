import { describe, expect, it } from 'vitest';

import { testBoot } from '@/components/test-boot';
import { createHelpLists } from '@/features/help/stores/help';

describe(createHelpLists, () => {
  it('says a read that failed in the help’s words, the lists dropped', async () => {
    expect.assertions(1);
    testBoot();
    const lists = createHelpLists({ readHelp: () => Promise.reject(new Error('gone')) });
    await lists.open();
    expect([lists.state.get().kept, lists.state.get().failed]).toStrictEqual([null, 'ui_help_lists_failed:gone']);
  });
});
