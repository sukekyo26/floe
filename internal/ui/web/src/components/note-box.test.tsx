import { renderToString } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { NoteBox } from '@/components/note-box';

// The marks by the start of their first path: InfoIcon's circle, AlertIcon's triangle
const INFO = '<circle cx="12" cy="12" r="9"';
const ALERT = '<path d="M10.3 4.2';

describe(NoteBox, () => {
  it('says a note by the info mark, as a note, its title in bold', () => {
    expect.assertions(3);
    const html = renderToString(<NoteBox title="Read">words</NoteBox>);
    expect(html).toMatch(/^<div role="note"/);
    expect(html).toContain(INFO);
    expect(html).toMatch(/<b class="[^"]*">Read<\/b>/);
  });

  it('says a mistake by the triangle, read out as it comes only when asked, and no bold line without a title', () => {
    expect.assertions(4);
    const quiet = renderToString(<NoteBox tone="mistake">bad</NoteBox>);
    expect(quiet).toContain(ALERT);
    expect(quiet).not.toContain('role=');
    expect(quiet).not.toContain('<b');
    expect(
      renderToString(
        <NoteBox tone="mistake" alert>
          bad
        </NoteBox>,
      ),
    ).toMatch(/^<div role="alert"/);
  });
});
