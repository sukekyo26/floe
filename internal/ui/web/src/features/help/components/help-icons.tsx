import { useRef, useState } from 'react';

import { Button } from '@/components/button';
import { TEXT } from '@/components/fields';
import { PickSelect } from '@/components/pick-select';
import { searchIcons as searchIconsOf, type HelpRead, type IconsFound } from '@/features/help/api/help';
import { client } from '@/lib/api-client';
import { t } from '@/lib/t';

const H4 = 'mt-1 mb-0 text-small font-semibold text-muted';
const PILL = 'rounded-full px-1.75 py-px text-label font-semibold';

// What a search has come to: none sent, sent and not answered, found, or the server's words of why not
export type Search =
  | { kind: 'none' }
  | { kind: 'going' }
  | { kind: 'found'; found: IconsFound }
  | { kind: 'failed'; said: string };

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
  const [got, setGot] = useState<Search>({ kind: 'none' });
  // Each search's number: an answer of one since gone is dropped
  const asked = useRef(0);
  const chosen = set || (sets.find((s) => s.builtin)?.set ?? '');
  if (!read || read.drawing) return null;

  const submit = () => {
    if (!words.trim()) return;
    const at = ++asked.current;
    setGot({ kind: 'going' });
    search(chosen, words).then(
      (found) => {
        if (asked.current === at) setGot({ kind: 'found', found });
      },
      (err: unknown) => {
        if (asked.current === at) setGot({ kind: 'failed', said: err instanceof Error ? err.message : String(err) });
      },
    );
  };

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
              <span className="flex flex-wrap items-center gap-1.5">
                <b className="font-mono text-small">{s.set}</b>
                {s.said ? null : (
                  <span className={`${PILL} bg-sel text-muted`}>
                    {t(s.builtin ? 'ui_help_icons_builtin' : 'ui_help_icons_fetched')}
                  </span>
                )}
              </span>
              <span className="text-small text-muted">{s.about}</span>
              {s.said ? (
                <span
                  data-testid="icons-said"
                  className="font-mono text-label wrap-anywhere whitespace-pre-wrap text-danger"
                >
                  {s.said}
                </span>
              ) : (
                <span data-testid="icons-count" className="text-label text-faint">
                  {t('ui_help_icons_count', s.count.toLocaleString(), s.version)}
                </span>
              )}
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
            submit();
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
            {sets.map((s) => (
              <option key={s.set} value={s.set}>
                {s.set}
              </option>
            ))}
          </PickSelect>
          <input
            id="help-icons-words"
            type="search"
            aria-label={t('ui_help_icons_words')}
            placeholder={t('ui_help_icons_words')}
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
        <IconsGot got={got} />
      </section>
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
        <p data-testid="icons-failed" className="m-0 text-small wrap-anywhere whitespace-pre-wrap text-danger">
          {got.said}
        </p>
      );
    case 'found': {
      const { total, icons, none } = got.found;
      if (total === 0)
        return (
          <p data-testid="icons-none" className="m-0 text-small wrap-anywhere whitespace-pre-wrap text-muted">
            {none}
          </p>
        );
      return (
        <>
          <p data-testid="icons-total" className="m-0 text-small text-muted">
            {total > icons.length ? t('ui_help_icons_more', total, icons.length) : t('ui_help_icons_found', total)}
          </p>
          <ul
            data-testid="icons-found"
            className="m-0 grid list-none grid-cols-[repeat(auto-fill,minmax(8.5rem,1fr))] gap-2 p-0"
          >
            {icons.map((icon) => (
              <li
                key={icon.name}
                data-name={icon.name}
                className="grid justify-items-center gap-1.5 rounded-small border border-line bg-frame-bg p-2"
              >
                <img src={icon.svg} alt={icon.name} className="size-10 object-contain" />
                <code className="font-mono text-label wrap-anywhere text-muted select-all">{icon.name}</code>
              </li>
            ))}
          </ul>
        </>
      );
    }
  }
}
