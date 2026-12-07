import { useState, type CSSProperties } from 'react';

import { Button } from '@/components/button';
import { TEXT } from '@/components/input-block';
import { NoteBox } from '@/components/note-box';
import { PickSelect } from '@/components/pick-select';
import { searchIcons as searchIconsOf, type HelpRead, type IconSet, type IconsFound } from '@/features/help/api/help';
import { createIconSearch, type Search } from '@/features/help/stores/icon-search';
import { useStore } from '@/hooks/use-store';
import { client } from '@/lib/api-client';
import { t } from '@/lib/t';
import type { MessageKey } from '@/types/messages.gen';
import type { CssVars } from '@/utils/css-vars';

const H4 = 'mt-1 mb-0 text-small font-semibold text-muted';
const PILL = 'rounded-full px-1.75 py-px text-label font-semibold';

interface HelpIconsProps {
  readonly read: HelpRead | null;
  readonly search?: (set: string, words: string) => Promise<IconsFound>;
}

// HelpIcons is the icon sets the server holds, a card each (built in, fetched with how many, or why not: how to fetch
// it), and a search of one, its icons drawn as the images they are
export function HelpIcons({ read, search = (set, words) => searchIconsOf(client, set, words) }: HelpIconsProps) {
  const sets = read?.icons ?? [];
  const [set, setSet] = useState('');
  const [words, setWords] = useState('');
  const [searching] = useState(() => createIconSearch(search));
  const got = useStore(searching.state);
  // The sets that can be searched: those of the server, none not fetched or broken
  const kept = sets.filter((s) => !s.absent && !s.said);
  const chosen = set || (kept[0]?.set ?? '');
  if (!read || read.drawing) return null;

  return (
    <>
      <section aria-labelledby="help-icons-sets" className="grid gap-2.5">
        <h4 id="help-icons-sets" className={H4}>
          {t('ui_help_icons_sets')}
        </h4>
        <ul className="m-0 grid list-none grid-cols-[repeat(auto-fill,minmax(17rem,1fr))] gap-2.5 p-0">
          {sets.map((s) => (
            <li
              key={s.set}
              data-name={s.set}
              className="grid content-start gap-1 rounded-menu border border-line bg-frame-bg px-3.5 py-2.5"
            >
              <SetCard set={s} />
            </li>
          ))}
        </ul>
      </section>
      <section aria-labelledby="help-icons-search" className="grid gap-2.5">
        <h4 id="help-icons-search" className={H4}>
          {t('ui_help_icons_search')}
        </h4>
        <form
          className="flex flex-wrap items-center gap-2"
          onSubmit={(e) => {
            e.preventDefault();
            void searching.ask(chosen, words);
          }}
        >
          <PickSelect
            id="help-icons-set"
            label={t('ui_help_icons_set')}
            value={chosen}
            onChange={(e) => {
              setSet(e.target.value);
            }}
          >
            {kept.map((s) => (
              <option key={s.set} value={s.set}>
                {s.set}
              </option>
            ))}
          </PickSelect>
          <input
            id="help-icons-words"
            type="search"
            aria-label={t('ui_help_icons_words')}
            value={words}
            onChange={(e) => {
              setWords(e.target.value);
            }}
            className={`${TEXT} max-w-64 flex-1`}
          />
          <Button type="submit" testid="help-icons-go">
            {t('ui_help_icons_search')}
          </Button>
        </form>
        <div aria-live="polite" className="grid gap-2.5">
          <IconsGot got={got} />
        </div>
      </section>
    </>
  );
}

// setState is the mark of a set: built in, fetched, not fetched, or none for one whose index cannot be read
function setState(s: IconSet): MessageKey | null {
  if (s.absent) return 'ui_help_icons_absent';
  if (s.said) return null;
  return s.builtin ? 'ui_help_icons_builtin' : 'ui_help_icons_fetched';
}

// SetCard is a set's name, built in or fetched, what it holds, and how many of which version; or, not fetched, a note to
// ask an agent to add it (the agent's command tells the rest); or why its index cannot be read, in the colour of a mistake
function SetCard({ set: s }: { readonly set: IconSet }) {
  const state = setState(s);
  return (
    <>
      <span className="flex flex-wrap items-center gap-1.5">
        <b className="font-mono text-small">{s.set}</b>
        {state ? <span className={`${PILL} bg-sel text-muted`}>{t(state)}</span> : null}
      </span>
      <span className="text-small text-muted">{s.about}</span>
      {s.absent ? (
        <NoteBox testid="icons-absent">{t('ui_help_icons_ask', s.title)}</NoteBox>
      ) : s.said ? (
        <NoteBox testid="icons-said" tone="error">
          <span className="font-mono">{s.said}</span>
        </NoteBox>
      ) : (
        <span data-testid="icons-count" className="text-label text-faint">
          {t('ui_help_icons_count', s.count.toLocaleString(), s.version)}
        </span>
      )}
    </>
  );
}

// IconsGot is what a search came to: the icons with their names, how many of how many, or why none
export function IconsGot({ got }: { readonly got: Search }) {
  switch (got.kind) {
    case 'none':
      return <p className="m-0 text-small text-muted">{t('ui_help_icons_hint')}</p>;
    case 'going':
      return null;
    case 'failed':
      return (
        <NoteBox testid="icons-failed" tone="error">
          {got.said}
        </NoteBox>
      );
    case 'found': {
      const { total, icons, none, unread, unreadSaid } = got.found;
      if (total === 0)
        return (
          <p data-testid="icons-none" className="m-0 text-small wrap-anywhere whitespace-pre-wrap text-muted">
            {none}
          </p>
        );
      return (
        <>
          <p data-testid="icons-total" className="m-0 text-small text-muted">
            {total > icons.length + (unread ?? 0)
              ? t('ui_help_icons_more', total, icons.length)
              : t('ui_help_icons_found', total)}
          </p>
          {unread ? (
            <NoteBox testid="icons-unread" tone="warning">
              {t('ui_help_icons_unread_failed', unread, unreadSaid ?? '')}
            </NoteBox>
          ) : null}
          <ul
            data-testid="icons-found"
            className="m-0 grid list-none grid-cols-[repeat(auto-fill,minmax(8.5rem,1fr))] gap-2 p-0"
          >
            {icons.map((icon) => (
              <li
                key={icon.name}
                data-name={icon.name}
                className="grid content-start justify-items-center gap-1.5 rounded-small border border-line bg-frame-bg p-2"
              >
                {icon.colour === undefined ? (
                  <img src={icon.svg} alt="" className="size-10 object-contain" />
                ) : (
                  <Logo svg={icon.svg} colour={icon.colour} />
                )}
                <code className="font-mono text-label wrap-anywhere text-muted select-all">{icon.name}</code>
              </li>
            ))}
          </ul>
        </>
      );
    }
  }
}

// LIMIT: a logo of a colour near the white ground is not seen, and in print, which drops grounds, no logo is.
// Logo is a logo of a set of one colour, painted in its brand's colour as a diagram draws it: the SVG, a base64 data
// URI the server makes, is its mask. Forced colours would paint its ground over, so it takes the text's colour there.
function Logo({ svg, colour }: { svg: string; colour: string }) {
  const vars: CssVars = { '--brand': `#${colour}`, '--mask': `url("${svg}")` };
  return (
    <span
      aria-hidden="true"
      data-brand
      style={vars as CSSProperties}
      className="block size-10 bg-(--brand) mask-(--mask) mask-contain mask-center mask-no-repeat forced-colors:bg-[CanvasText]"
    />
  );
}
