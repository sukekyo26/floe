import type { HelpRead } from '@/features/help/api/help';
import type { HelpState } from '@/features/help/stores/help';
import { t } from '@/lib/t';
import type { KitEntry } from '@/types/kit';
import type { MessageKey } from '@/types/messages.gen';

const H4 = 'mt-1 mb-0 text-small font-semibold text-muted';
const CODE = 'rounded-small bg-subtle px-1.25 py-0.5 font-mono text-label wrap-anywhere';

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

// HelpOwn is where one's own are read from, and the commands that make and check them and tell how to write them
export function HelpOwn({ read }: { readonly read: HelpRead | null }) {
  return (
    <div className="overflow-x-auto">
      <table className="w-full border-collapse text-small [&_td]:border-t [&_td]:border-line [&_td]:px-2 [&_td]:py-2 [&_td]:align-top [&_th]:px-2 [&_th]:pb-1.5 [&_th]:text-left [&_th]:font-semibold [&_th]:text-muted">
        <thead>
          <tr>
            <th scope="col">
              <span className="sr-only">{t('ui_help_own')}</span>
            </th>
            <th scope="col">{t('ui_help_own_folder')}</th>
            <th scope="col">{t('ui_help_own_make')}</th>
            <th scope="col">{t('ui_help_own_check')}</th>
            <th scope="col">{t('ui_help_own_guide')}</th>
          </tr>
        </thead>
        <tbody>
          {OWN.map(({ kind, name, command }) => (
            <tr key={kind}>
              <th scope="row" className="border-t border-line font-semibold whitespace-nowrap text-fg">
                {t(name)}
              </th>
              <td>
                <code data-testid="help-dir" className={CODE}>
                  {read?.dirs[kind] ?? ''}
                </code>
              </td>
              <td>
                <code className={CODE}>{`floe ${command} new <name>`}</code>
              </td>
              <td>
                <code className={CODE}>{`floe ${command} check`}</code>
              </td>
              <td>
                <code className={CODE}>{`floe ${command} guide`}</code>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
