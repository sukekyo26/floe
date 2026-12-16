import { renderToString } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { testBoot } from '@/components/test-boot';
import { CommentCard } from '@/features/answers/components/comment-card';

const done = () => Promise.resolve(true);

describe(CommentCard, () => {
  it('says a place gone from the latest version, with nothing to show in the page, and nothing of one changed', () => {
    expect.assertions(1);
    testBoot();
    // The server tells stale too, of which the card says nothing
    const c = { id: 'c.1', pointer: '/a', line: 1, head: 'a', text: 'w', at: '', version: 1, reply: '', stale: true };
    const shown = [false, true].map((lost) => {
      const html = renderToString(
        <CommentCard c={{ ...c, lost }} held={false} onDelete={done} onShow={() => undefined} />,
      );
      return [html.includes('_note"'), html.includes('ui_comment_lost'), html.includes('data-testid="comment-show"')];
    });
    expect(shown).toStrictEqual([
      [false, false, true],
      [true, true, false],
    ]);
  });
});
