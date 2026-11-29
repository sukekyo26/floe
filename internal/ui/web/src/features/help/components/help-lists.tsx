import type { HelpRead } from '@/features/help/api/help';
import type { HelpState } from '@/features/help/stores/help';
import { t } from '@/lib/t';
import type { KitEntry } from '@/types/kit';
import type { MessageKey } from '@/types/messages.gen';

const H4 = 'mt-1 mb-0 text-small font-semibold text-muted';
const CODE = 'rounded-small bg-subtle px-1.25 py-0.5 font-mono text-label';

export type Listed = 'templates' | 'parts' | 'themes';

const HEADING: Record<Listed, MessageKey> = {
  templates: 'ui_help_templates_list',
  parts: 'ui_help_parts_list',
  themes: 'ui_help_themes_list',
};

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

// HelpList is one of the lists, a card each: its name, built-in or yours, and what it is
export function HelpList({ of, read }: { readonly of: Listed; readonly read: HelpRead | null }) {
  if (!read || read.drawing) return null;
  const entries: KitEntry[] = read[of];
  return (
    <section aria-labelledby={`help-${of}-list`} className="grid gap-2.5">
      <h4 id={`help-${of}-list`} className={H4}>
        {t(HEADING[of], entries.length)}
      </h4>
      <ul
        data-testid="help-list"
        className="m-0 grid list-none grid-cols-[repeat(auto-fill,minmax(17rem,1fr))] gap-2.5 p-0"
      >
        {entries.map((e) => (
          <li
            key={e.name}
            data-name={e.name}
            className="grid content-start gap-1 rounded-menu border border-line bg-frame-bg px-3.5 py-2.5"
          >
            <span className="flex flex-wrap items-center gap-2">
              <b className="font-mono text-small">{e.name}</b>
              <span
                data-testid="help-kind"
                className={`rounded-full px-2 text-label ${e.dir ? 'bg-new-soft text-new' : 'bg-subtle text-muted'}`}
              >
                {t(e.dir ? 'ui_help_yours' : 'ui_help_builtin')}
              </span>
            </span>
            {e.about ? (
              <span title={e.about} className="line-clamp-3 text-small text-muted">
                {e.about}
              </span>
            ) : null}
          </li>
        ))}
      </ul>
    </section>
  );
}

const OWN: readonly { kind: Listed; name: MessageKey; command: string }[] = [
  { kind: 'templates', name: 'ui_help_templates', command: 'template' },
  { kind: 'parts', name: 'ui_help_parts', command: 'part' },
  { kind: 'themes', name: 'ui_help_themes', command: 'theme' },
];

// HelpOwn is where one's own are read from, and the commands that make and check them and tell how to write them, a card
// each
export function HelpOwn({ read }: { readonly read: HelpRead | null }) {
  return (
    <div className="grid gap-2.5">
      {OWN.map(({ kind, name, command }) => (
        <section
          key={kind}
          aria-labelledby={`help-own-${kind}`}
          className="grid gap-2 rounded-menu border border-line bg-frame-bg px-4 py-3"
        >
          <h4 id={`help-own-${kind}`} className="m-0 text-small font-bold">
            {t(name)}
          </h4>
          <dl className="m-0 grid grid-cols-[6rem_minmax(0,1fr)] items-baseline gap-x-3 gap-y-1.5 text-small [&_dd]:m-0 [&_dt]:text-muted">
            <dt>{t('ui_help_own_folder')}</dt>
            <dd>
              <code data-testid="help-dir" className={`${CODE} wrap-anywhere`}>
                {read?.dirs[kind] ?? ''}
              </code>
            </dd>
            <dt>{t('ui_help_own_make')}</dt>
            <dd>
              <code className={`${CODE} whitespace-nowrap`}>{`floe ${command} new <name>`}</code>
            </dd>
            <dt>{t('ui_help_own_check')}</dt>
            <dd>
              <code className={`${CODE} whitespace-nowrap`}>{`floe ${command} check`}</code>
            </dd>
            <dt>{t('ui_help_own_guide')}</dt>
            <dd>
              <code className={`${CODE} whitespace-nowrap`}>{`floe ${command} guide`}</code>
            </dd>
          </dl>
        </section>
      ))}
    </div>
  );
}
