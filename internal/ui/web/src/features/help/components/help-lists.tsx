import { useRef } from 'react';

import { SampleShot, sampleHref } from '@/components/sample-shot';
import { TextLink } from '@/components/text-link';
import type { HelpRead } from '@/features/help/api/help';
import type { HelpState } from '@/features/help/stores/help';
import { useShrink } from '@/hooks/use-shrink';
import { t } from '@/lib/t';
import type { KitEntry } from '@/types/kit';
import type { MessageKey } from '@/types/messages.gen';

const H4 = 'mt-1 mb-0 text-small font-semibold text-muted';
const CODE = 'rounded-small bg-subtle px-1.25 py-0.5 font-mono text-label';

export type Listed = 'templates' | 'parts' | 'themes';

// Why the lists are not shown: still read, failed, or one's own that cannot be read, its mistakes as the server words them
export function ListsWhy({ state }: { readonly state: HelpState }) {
  if (state.failed) return <p className="m-0 text-small font-semibold text-danger">{state.failed}</p>;
  const drawing = state.read?.drawing;
  if (!drawing) return null;
  const said =
    drawing.failure ?? (drawing.mistakes ?? []).map((m) => (m.file ? `${m.file}: ${m.text}` : m.text)).join('\n');
  return (
    <div className="grid gap-1.5">
      <p className="m-0 text-small font-semibold text-danger">{t('ui_help_lists_broken')}</p>
      <p className="m-0 rounded-small bg-danger-soft px-4 py-3 font-mono text-small wrap-anywhere whitespace-pre-wrap text-danger">
        {said}
      </p>
    </div>
  );
}

// Shown is a list whose entries have a sample the server draws, of the parts those with an example: each card shows it
// shrunk, with a link to it larger
const SHOWN: Readonly<Record<Listed, 'themes' | 'templates' | 'parts'>> = {
  templates: 'templates',
  themes: 'themes',
  parts: 'parts',
};

// Cards are entries, a card each: its sample if it has one, its name and what it is. Each list watches its own samples'
// widths, as a section is drawn only when it is chosen
function Cards({ entries, of }: { readonly entries: readonly KitEntry[]; readonly of: Listed }) {
  const box = useRef<HTMLUListElement>(null);
  useShrink(box, entries);
  return (
    <ul ref={box} className="m-0 grid list-none grid-cols-[repeat(auto-fill,minmax(17rem,1fr))] gap-2.5 p-0">
      {entries.map((e) => {
        const kind = of !== 'parts' || e.sample ? SHOWN[of] : null;
        return (
          <li
            key={e.name}
            data-name={e.name}
            className="grid content-start gap-1 rounded-menu border border-line bg-frame-bg px-3.5 py-2.5"
          >
            {kind ? <SampleShot src={sampleHref(kind, e.name)} title={e.name} /> : null}
            <span className="flex items-baseline gap-2">
              <b className="font-mono text-small">{e.name}</b>
              {kind ? (
                <span className="ml-auto text-label">
                  <TextLink href={sampleHref(kind, e.name)} target="_blank" rel="noopener" data-testid="sample-larger">
                    {t('ui_help_larger')} ↗
                  </TextLink>
                </span>
              ) : null}
            </span>
            {e.about ? (
              <span title={e.about} className="line-clamp-3 text-small text-muted">
                {e.about}
              </span>
            ) : null}
          </li>
        );
      })}
    </ul>
  );
}

// HelpList is one of the lists in two: the built-in ones, and one's own, or where to read how to have them made
export function HelpList({ of, read }: { readonly of: Listed; readonly read: HelpRead | null }) {
  if (!read || read.drawing) return null;
  const entries: KitEntry[] = read[of];
  const builtin = entries.filter((e) => !e.dir);
  const own = entries.filter((e) => e.dir);
  return (
    <>
      <section data-testid="help-builtin" aria-labelledby={`help-${of}-builtin`} className="grid gap-2.5">
        <h4 id={`help-${of}-builtin`} className={H4}>
          {t('ui_help_builtin_list', builtin.length)}
        </h4>
        <Cards entries={builtin} of={of} />
      </section>
      <section data-testid="help-own" aria-labelledby={`help-${of}-own`} className="grid gap-2.5">
        <h4 id={`help-${of}-own`} className={H4}>
          {t('ui_help_own_list', own.length)}
        </h4>
        {own.length > 0 ? (
          <Cards entries={own} of={of} />
        ) : (
          <p data-testid="help-own-none" className="m-0 text-small text-muted">
            {t('ui_help_own_none')}
          </p>
        )}
      </section>
    </>
  );
}

const OWN: readonly { kind: Listed; name: MessageKey; command: string }[] = [
  { kind: 'templates', name: 'ui_help_templates', command: 'template' },
  { kind: 'parts', name: 'ui_help_parts', command: 'part' },
  { kind: 'themes', name: 'ui_help_themes', command: 'theme' },
];

const DL =
  'm-0 grid grid-cols-[7rem_minmax(0,1fr)] items-baseline gap-x-3 gap-y-1.5 text-small [&_dd]:m-0 [&_dt]:font-semibold';

// HelpOwn is the guides one's agent reads to make one's own, and, small, the folders this server reads them from
export function HelpOwn({ read }: { readonly read: HelpRead | null }) {
  return (
    <>
      <section aria-labelledby="help-own-guides" className="grid gap-2.5">
        <h4 id="help-own-guides" className={H4}>
          {t('ui_help_own_guides')}
        </h4>
        <dl className={DL}>
          {OWN.map(({ kind, name, command }) => (
            <div key={kind} className="contents">
              <dt>{t(name)}</dt>
              <dd>
                <code className={`${CODE} whitespace-nowrap`}>{`floe ${command} guide`}</code>
              </dd>
            </div>
          ))}
        </dl>
      </section>
      <section aria-labelledby="help-own-dirs" className="grid gap-1.5 text-label text-muted">
        <h4 id="help-own-dirs" className="m-0 text-label font-semibold">
          {t('ui_help_own_dirs')}
        </h4>
        <dl className="m-0 grid grid-cols-[7rem_minmax(0,1fr)] gap-x-3 gap-y-1 [&_dd]:m-0">
          {OWN.map(({ kind, name }) => (
            <div key={kind} className="contents">
              <dt>{t(name)}</dt>
              <dd data-testid="help-dir" className="font-mono wrap-anywhere">
                {read?.dirs[kind] ?? ''}
              </dd>
            </div>
          ))}
        </dl>
      </section>
    </>
  );
}
