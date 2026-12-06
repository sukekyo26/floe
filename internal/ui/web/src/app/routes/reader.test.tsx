import { renderToString } from 'react-dom/server';
import { describe, expect, it, onTestFinished } from 'vitest';

import { PageReader } from '@/app/routes/reader';
import type { Openers } from '@/components/page-menu';
import { testBoot } from '@/components/test-boot';
import { beside, type Question } from '@/features/answers/stores/answers';
import { openPage } from '@/stores/open-page';
import { pages } from '@/stores/pages';
import type { Page } from '@/types/page';

const page: Page = {
  slug: 'p',
  title: 'Notes',
  description: '',
  createdAt: '',
  updatedAt: '',
  taskProject: '',
  versionCount: 2,
};
const question: Question = {
  id: 'q',
  number: 1,
  question: 'Q',
  options: [],
  many: false,
  recommend: '',
  shown: { question: 'Q', options: [] },
  answer: null,
};

describe(PageReader, () => {
  it('leads the answers of a page beside the list, at any version, to its page whole at the latest', () => {
    expect.assertions(1);
    testBoot();
    const before = { pages: pages.state.get(), picked: openPage.picked.get(), beside: beside.state.get() };
    onTestFinished(() => {
      pages.state.set(before.pages);
      openPage.picked.set(before.picked);
      beside.state.set(before.beside);
    });
    pages.state.set({ ...before.pages, read: true, entries: [page] });
    openPage.picked.set({ slug: 'p', file: '', v: 2 });
    beside.state.set({ ...before.beside, slug: 'p', page: { version: 1, confirmed: false, questions: [question] } });
    const html = renderToString(<PageReader openers={{} as Openers} keys={new Set()} onKey={() => undefined} />);
    expect(html).toMatch(/<a id="read-answers" href="\/a\/p\/"/);
  });
});
