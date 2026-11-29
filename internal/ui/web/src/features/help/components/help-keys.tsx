import type { ReactNode } from 'react';

import { keyGroups, type KeyGroup } from '@/features/help/utils/sections';
import { t } from '@/lib/t';
import type { MessageKey } from '@/types/messages.gen';
import type { Screen } from '@/types/screen';

const KBD =
  'rounded-small border border-line bg-subtle px-1.5 py-0.75 font-mono text-label leading-none whitespace-nowrap text-muted';
const KEYS_DL =
  'm-0 grid grid-cols-[6.5rem_minmax(0,1fr)] items-baseline gap-x-3 gap-y-1.5 text-small [&_dd]:m-0 [&_dt]:flex [&_dt]:items-center [&_dt]:gap-1';

const Kbd = ({ children, mod = false }: { readonly children: ReactNode; readonly mod?: boolean }) =>
  mod ? (
    <kbd data-testid="mod" className={KBD}>
      {children}
    </kbd>
  ) : (
    <kbd className={KBD}>{children}</kbd>
  );

// A key and what it does: keys, each a cap, pressed one or another
type Row = readonly [readonly string[], MessageKey];

const ROWS: Record<KeyGroup, readonly Row[]> = {
  list: [
    [['j', '↓'], 'ui_keys_next_row'],
    [['k', '↑'], 'ui_keys_prev_row'],
    [['Enter'], 'ui_keys_whole'],
    [['x'], 'ui_keys_select'],
    [['f'], 'ui_view_favorites'],
    [['d'], 'ui_keys_diff'],
    [['/'], 'ui_keys_search'],
  ],
  tasks: [
    [['j', '↓'], 'ui_keys_next_row'],
    [['k', '↑'], 'ui_keys_prev_row'],
    [['Enter'], 'ui_keys_open_task'],
    [['h'], 'ui_tasks_back'],
    [['f'], 'ui_view_favorites'],
    [['/'], 'ui_keys_find'],
  ],
  frame: [
    [['j'], 'ui_keys_next_page'],
    [['k'], 'ui_keys_prev_page'],
    [['h'], 'ui_help_keys_back'],
    [['f'], 'ui_view_favorites'],
    [['d'], 'ui_help_keys_diff'],
    [['n'], 'ui_diff_next'],
    [['p'], 'ui_diff_prev'],
    [['/'], 'ui_keys_find'],
  ],
};

const NAME: Record<KeyGroup, MessageKey> = {
  list: 'ui_screen_pages',
  tasks: 'ui_help_keys_tasks',
  frame: 'ui_help_keys_frame',
};

// The note under a group, of the keys inside a page: the list's and a task's page's, or a page whole's
const NOTE: Record<KeyGroup, 'ui_keys_note_list' | 'ui_keys_note_frame'> = {
  list: 'ui_keys_note_list',
  tasks: 'ui_keys_note_list',
  frame: 'ui_keys_note_frame',
};

const Keys = ({ rows }: { readonly rows: readonly Row[] }) => (
  <dl className={KEYS_DL}>
    {rows.map(([keys, what]) => (
      <div key={what} className="contents">
        <dt>
          {keys.map((k) => (
            <Kbd key={k}>{k}</Kbd>
          ))}
        </dt>
        <dd>{t(what)}</dd>
      </div>
    ))}
  </dl>
);

// HelpKeys is the shortcuts of every screen, a group each, the screen's first and marked; then those of anywhere
export function HelpKeys({ screen, mac }: { readonly screen: Screen; readonly mac: boolean }) {
  const mod = mac ? '⌘' : 'Ctrl';
  const note = (key: 'ui_keys_note_list' | 'ui_keys_note_frame') => (mac ? t(key).replace('Ctrl+K', '⌘K') : t(key));
  const groups = keyGroups(screen);
  return (
    <div className="grid gap-5">
      <div className="grid grid-cols-[repeat(auto-fill,minmax(15rem,1fr))] gap-3">
        {groups.map((group, i) => (
          <section
            key={group}
            id={`keys-${group}`}
            data-testid="keys-part"
            data-now={i === 0 ? 'true' : undefined}
            aria-labelledby={`keys-${group}-name`}
            className={`grid content-start gap-2.5 rounded-menu border bg-frame-bg px-4 py-3 ${i === 0 ? 'border-faint shadow-sm' : 'border-line'}`}
          >
            <h4 id={`keys-${group}-name`} className="m-0 flex items-center gap-2 text-small font-bold">
              {t(NAME[group])}
              {i === 0 ? (
                <span className="rounded-full bg-ins-soft px-2 text-label font-semibold text-ins">
                  {t('ui_keys_now')}
                </span>
              ) : null}
            </h4>
            <Keys rows={ROWS[group]} />
            <p id={`keys-note-${group}`} className="m-0 text-label text-muted">
              {note(NOTE[group])}
            </p>
          </section>
        ))}
      </div>
      <section aria-labelledby="keys-any-name" className="grid gap-2.5">
        <h4 id="keys-any-name" className="m-0 text-small font-bold">
          {t('ui_help_keys_any')}
        </h4>
        <dl className={`${KEYS_DL} max-w-md`}>
          <dt>
            <Kbd mod>{mod}</Kbd>
            <Kbd>K</Kbd>
          </dt>
          <dd>{t('ui_keys_find')}</dd>
          <dt>
            <Kbd>?</Kbd>
          </dt>
          <dd>{t('ui_keys_this')}</dd>
          <dt>
            <Kbd>Esc</Kbd>
          </dt>
          <dd>{t('ui_keys_close')}</dd>
        </dl>
      </section>
    </div>
  );
}
