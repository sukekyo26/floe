import { renderToString } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { Brand } from '@/components/brand';
import { testBoot } from '@/components/test-boot';

describe(Brand, () => {
  it('leads to the page list as it opens, unless given the list the tab last had', () => {
    expect.assertions(1);
    testBoot();
    const href = (html: string) => /href="([^"]*)"/.exec(html)?.[1];
    expect([href(renderToString(<Brand />)), href(renderToString(<Brand href="/?view=fav" />))]).toStrictEqual([
      '/',
      '/?view=fav',
    ]);
  });
});
