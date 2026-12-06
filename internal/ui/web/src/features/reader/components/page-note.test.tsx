import { renderToString } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { testBoot } from '@/components/test-boot';
import { PageNote } from '@/features/reader/components/page-note';
import type { Client } from '@/lib/api-client';
import { createPageNote } from '@/stores/page-note';

describe(PageNote, () => {
  it('leads from the words of a page newly at another version to its diff', () => {
    expect.assertions(1);
    testBoot();
    const note = createPageNote({ client: {} as Client });
    note.note.set({ slug: 'a', read: 1, changed: 2 });
    expect(renderToString(<PageNote slug="a" note={note} />)).toMatch(/<a [^>]*href="\/a\/a\/\?diff"/);
  });
});
