import { describe, expect, it } from 'vitest';

import { pageMessage, type MessageFrom } from '@/utils/page-message';

const here = 'http://127.0.0.1:7325';
const from = (change: Partial<MessageFrom> = {}): MessageFrom => ({
  frame: 'beside',
  fromShown: true,
  origin: 'null',
  givenPath: '/a/p/',
  focused: true,
  modalOpen: false,
  keys: new Set(['/', '?', 'a']),
  here,
  ...change,
});
const served = { pagePath: '/a/p/', pageServed: { n: 2, at: 't' } };

describe(pageMessage, () => {
  it('takes no message but of the iframe shown, of origin null', () => {
    expect.assertions(2);
    expect(pageMessage(served, from({ fromShown: false }))).toStrictEqual([]);
    expect(pageMessage(served, from({ origin: here }))).toStrictEqual([]);
  });

  it('passes a key of the table and of PAGE_KEYS while the iframe has the focus, whatever path the page is at', () => {
    expect.assertions(1);
    expect([
      pageMessage({ pageKey: '/', pagePath: '/elsewhere' }, from()),
      pageMessage({ pageKey: 'x' }, from()),
      // In the table but no key a page may pass (archive)
      pageMessage({ pageKey: 'a' }, from()),
      pageMessage({ pageKey: '/' }, from({ focused: false })),
      // Under a modal the iframe is inert: no key pressed in the page comes
      pageMessage({ pageKey: '/' }, from({ modalOpen: true })),
      pageMessage({ pageKey: 1 }, from()),
    ]).toStrictEqual([[{ kind: 'key', key: '/' }], [], [], [], [], []]);
  });

  it('moves to the list or a page whole of floe alone, and throws a message of no URL away whole', () => {
    expect.assertions(2);
    const open = (to: string) => pageMessage({ pageOpen: to }, from());
    expect([
      open('/'),
      open('/a/q/'),
      open('/tasks'),
      open('/a/q/?raw'),
      open('https://example.com/a/q/'),
    ]).toStrictEqual([[{ kind: 'open', href: `${here}/` }], [{ kind: 'open', href: `${here}/a/q/` }], [], [], []]);
    expect(pageMessage({ pageOpen: 'http://[', pageKey: '/', ...served }, from())).toStrictEqual([]);
  });

  it('reads the rest only from the path the iframe was given', () => {
    expect.assertions(2);
    expect(pageMessage({ ...served, pagePath: '/a/other/' }, from())).toStrictEqual([]);
    expect(pageMessage(served, from())).toStrictEqual([{ kind: 'served', mark: { n: 2, at: 't' } }]);
  });

  it('reads a diff changed again and nothing more of it, and a hash of the page whole alone', () => {
    expect.assertions(3);
    const changed = { ...served, pageChanged: true, pageHash: '#x' };
    expect(pageMessage(changed, from({ frame: 'diff' }))).toStrictEqual([{ kind: 'changed' }]);
    expect([
      pageMessage({ pagePath: '/a/p/', pageHash: '#x' }, from({ frame: 'whole' })),
      pageMessage({ pagePath: '/a/p/', pageHash: '' }, from({ frame: 'whole' })),
      pageMessage({ pagePath: '/a/p/', pageHash: 'x' }, from({ frame: 'whole' })),
      pageMessage({ pagePath: '/a/p/', pageHash: '#x' }, from()),
    ]).toStrictEqual([[{ kind: 'hash', hash: '#x' }], [{ kind: 'hash', hash: '' }], [], []]);
    expect(pageMessage(changed, from({ frame: 'whole' }))).toStrictEqual([
      { kind: 'hash', hash: '#x' },
      { kind: 'served', mark: { n: 2, at: 't' } },
    ]);
  });

  it('reads a version served of a whole number and a time', () => {
    expect.assertions(1);
    const read = (pageServed: unknown) => pageMessage({ pagePath: '/a/p/', pageServed }, from());
    expect([read({ n: 2.5, at: 't' }), read({ n: 2, at: 3 }), read(null)]).toStrictEqual([[], [], []]);
  });

  it('opens the pane at a question of the page whole alone, from the path it was given', () => {
    expect.assertions(1);
    const ask = { askOpen: 'layout', pagePath: '/a/p/' };
    expect([
      pageMessage(ask, from({ frame: 'whole' })),
      pageMessage(ask, from()),
      pageMessage({ ...ask, pagePath: '/a/p/?raw&v=1' }, from({ frame: 'whole' })),
      pageMessage({ askOpen: 1, pagePath: '/a/p/' }, from({ frame: 'whole' })),
    ]).toStrictEqual([[{ kind: 'askOpen', id: 'layout' }], [], [], []]);
  });

  it('is told the page whole is left, from the path it was given', () => {
    expect.assertions(1);
    const left = { askLeft: true, pagePath: '/a/p/' };
    expect([
      pageMessage(left, from({ frame: 'whole' })),
      pageMessage(left, from()),
      pageMessage({ ...left, pagePath: '/a/q/' }, from({ frame: 'whole' })),
    ]).toStrictEqual([[{ kind: 'askLeft' }], [], []]);
  });

  it('opens a place chosen of the page whole alone, from its path, while the reader chooses', () => {
    expect.assertions(1);
    const chose = { commentOpen: '/more/0', pagePath: '/a/p/' };
    const whole = from({ frame: 'whole', choosing: true });
    expect([
      pageMessage(chose, whole),
      pageMessage(chose, from({ frame: 'whole' })),
      pageMessage(chose, from({ choosing: true })),
      pageMessage(chose, from({ frame: 'diff', choosing: true })),
      pageMessage({ ...chose, pagePath: '/a/q/' }, whole),
      pageMessage({ ...chose, commentOpen: 1 }, whole),
      pageMessage(chose, { ...whole, origin: here }),
    ]).toStrictEqual([[{ kind: 'commentOpen', pointer: '/more/0' }], [], [], [], [], [], []]);
  });

  it('ends the choosing by Escape pressed in the page alone, which is no key of the table', () => {
    expect.assertions(1);
    const esc = { pageKey: 'Escape' };
    expect([
      pageMessage(esc, from({ choosing: true })),
      pageMessage(esc, from()),
      pageMessage(esc, from({ choosing: true, focused: false })),
      pageMessage(esc, from({ choosing: true, modalOpen: true })),
      pageMessage(esc, from({ keys: new Set(['Escape']) })),
    ]).toStrictEqual([[{ kind: 'commentEnd' }], [], [], [], []]);
  });
});
