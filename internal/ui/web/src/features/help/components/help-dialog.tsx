import { useLayoutEffect, useRef, useState, type KeyboardEvent, type ReactNode } from 'react';

import { Dialog, DialogActions, DialogClose, DialogHead } from '@/components/dialog';
import { HelpIcon } from '@/components/icons';
import { PickSelect } from '@/components/pick-select';
import { getBoot } from '@/config/boot';
import { HelpIcons } from '@/features/help/components/help-icons';
import { HelpKeys } from '@/features/help/components/help-keys';
import { HelpList, HelpOwn, ListsWhy } from '@/features/help/components/help-lists';
import { helpLists as pageLists, type HelpLists } from '@/features/help/stores/help';
import { CONTENTS, SECTIONS, type Section } from '@/features/help/utils/sections';
import { useStore } from '@/hooks/use-store';
import { t } from '@/lib/t';
import type { MessageKey } from '@/types/messages.gen';
import type { Screen } from '@/types/screen';
import { nextTab } from '@/utils/tabs';

interface HelpDialogProps {
  // open is the section it opens on, null while closed
  readonly open: Section | null;
  readonly screen: Screen;
  readonly mac: boolean;
  readonly onClosed: () => void;
  readonly lists?: HelpLists;
}

const LEAD = 'm-0 text-small leading-relaxed text-fg';
const DL =
  'm-0 grid grid-cols-[8.5rem_minmax(0,1fr)] items-baseline gap-x-3 gap-y-2 text-small [&_dd]:m-0 [&_dd]:text-muted [&_dt]:font-semibold';

// Part is a part of a section under its heading
const Part = ({ title, children }: { readonly title: MessageKey; readonly children: ReactNode }) => (
  <section className="grid gap-2.5">
    <h4 className="m-0 text-small font-semibold text-muted">{t(title)}</h4>
    {children}
  </section>
);

// Terms is a list of words and what they mean, each a key of the messages
const Terms = ({ rows }: { readonly rows: readonly (readonly [MessageKey, ReactNode])[] }) => (
  <dl className={DL}>
    {rows.map(([term, what]) => (
      <div key={term} className="contents">
        <dt>{t(term)}</dt>
        <dd>{what}</dd>
      </div>
    ))}
  </dl>
);

const FLOW: readonly (readonly [MessageKey, MessageKey | null])[] = [
  ['ui_help_flow_data', 'ui_help_flow_data_sub'],
  ['ui_help_flow_template', 'ui_help_flow_template_sub'],
  ['ui_help_flow_parts', 'ui_help_flow_parts_sub'],
  ['ui_help_flow_theme', 'ui_help_flow_theme_sub'],
  ['ui_help_flow_page', null],
];

// Flow is how a page is made, from the data file to the page
const Flow = () => (
  <ol className="m-0 flex list-none flex-wrap items-center gap-x-2 gap-y-2 p-0">
    {FLOW.map(([name, sub], i) => (
      <li key={name} className="flex items-center gap-2">
        {i > 0 ? (
          <span aria-hidden="true" className="text-faint">
            →
          </span>
        ) : null}
        <span className="grid rounded-menu border border-line bg-frame-bg px-3 py-1.5 text-small">
          <b className="font-semibold">{t(name)}</b>
          {sub ? <span className="text-label text-muted">{t(sub)}</span> : null}
        </span>
      </li>
    ))}
  </ol>
);

const LIST_TEXT = {
  templates: 'ui_help_templates_text',
  parts: 'ui_help_parts_text',
  themes: 'ui_help_themes_text',
} as const satisfies Record<string, MessageKey>;

const NAME: Readonly<Record<Section, MessageKey>> = Object.fromEntries(
  CONTENTS.flatMap((g) => g.sections.map((s) => [s.section, s.name])),
) as Record<Section, MessageKey>;

// moveSection is ↑ or ↓ (← →) on a section of the contents: the next one takes the focus and is chosen
function moveSection(e: KeyboardEvent<HTMLButtonElement>) {
  const key = e.key === 'ArrowDown' ? 'ArrowRight' : e.key === 'ArrowUp' ? 'ArrowLeft' : e.key;
  const tabs = [...(e.currentTarget.closest('[role=tablist]')?.querySelectorAll<HTMLElement>('[role=tab]') ?? [])];
  const at = tabs.indexOf(e.currentTarget);
  const to = nextTab(at, tabs.length, key);
  if (to === at) return;
  e.preventDefault();
  tabs[to]?.focus();
  tabs[to]?.click();
}

// HelpDialog is the help of floe, one for every screen: its contents at the side (a choice at 40rem or less), one
// section shown. It opens on the section it is asked for; the lists of templates, parts and themes are read as it opens
export function HelpDialog({ open, screen, mac, onClosed, lists = pageLists }: HelpDialogProps) {
  const [section, setSection] = useState<Section>('floe');
  const [seen, setSeen] = useState<Section | null>(null);
  const panels = useRef<HTMLDivElement>(null);
  const state = useStore(lists.state);
  if (open !== seen) {
    setSeen(open);
    if (open) setSection(open);
  }
  useLayoutEffect(() => {
    if (open) void lists.open();
  }, [open, lists]);
  // Each section from its top: a closed modal has no layout, so this runs once it is open
  useLayoutEffect(() => {
    if (open && panels.current) panels.current.scrollTop = 0;
  }, [open, section]);

  const body = (s: Section): ReactNode => {
    switch (s) {
      case 'floe':
        return (
          <>
            <p className={LEAD}>{t('ui_help_floe_text')}</p>
            <Part title="ui_help_start">
              <p className={LEAD}>{t('ui_help_start_text')}</p>
            </Part>
            <Part title="ui_help_can">
              <Terms
                rows={[
                  ['ui_help_can_read', t('ui_help_can_read_text')],
                  ['ui_help_can_versions', t('ui_help_can_versions_text', getBoot().keepVersions)],
                  ['ui_view_new', t('ui_help_can_unread_text')],
                  ['ui_help_can_sort', t('ui_help_can_sort_text')],
                  ['ui_help_can_find', t('ui_help_can_find_text')],
                  ['ui_help_task', t('ui_help_can_tasks_text')],
                  ['ui_help_can_look', t('ui_help_can_look_text')],
                  ['ui_add_link_short', t('ui_help_can_link_text')],
                  ['ui_download', t('ui_help_can_download_text')],
                ]}
              />
            </Part>
            <Part title="ui_help_made">
              <Flow />
            </Part>
            <Part title="ui_help_other">
              <Terms rows={[['ui_help_repo', t('ui_help_repo_text')]]} />
            </Part>
          </>
        );
      case 'pages':
        return (
          <>
            <p data-testid="help-lead" className={LEAD}>
              {t('ui_help_pages_text')}
            </p>
            <Part title="ui_help_on_screen">
              <Terms
                rows={[
                  ['ui_help_shelf', t('ui_help_pages_shelf_text')],
                  ['ui_help_search', t('ui_help_search_text')],
                  ['ui_help_row', t('ui_help_pages_row_text')],
                  ['ui_help_menu', t('ui_help_menu_text')],
                  ['ui_help_beside', t('ui_help_beside_text')],
                  ['ui_help_bulk', t('ui_help_bulk_text')],
                  ['ui_help_news', t('ui_help_news_text')],
                  ['ui_add_link_short', t('ui_help_link_text')],
                ]}
              />
            </Part>
            <Part title="ui_help_words">
              <Terms
                rows={[
                  ['ui_view_new', t('ui_help_new_text')],
                  ['ui_view_favorites', t('ui_help_favorites_text')],
                  ['ui_state_archived', t('ui_help_archive_text')],
                  ['ui_project', t('ui_help_project_pages_text')],
                  ['ui_tags', t('ui_help_tags_text')],
                ]}
              />
            </Part>
          </>
        );
      case 'tasks': {
        // LIMIT: the four states are named here: add a state that store.States comes to have
        const states = [t('ui_state_todo'), t('ui_state_doing'), t('ui_state_done'), t('ui_state_archived')] as const;
        return (
          <>
            <p data-testid="help-lead" className={LEAD}>
              {t('ui_help_tasks_text')}
            </p>
            <Part title="ui_help_on_screen">
              <Terms
                rows={[
                  ['ui_help_shelf', t('ui_help_tasks_shelf_text', ...states)],
                  ['ui_help_row', t('ui_help_tasks_row_text')],
                  ['ui_help_task_page', t('ui_help_task_page_text')],
                ]}
              />
            </Part>
            <Part title="ui_help_words">
              <Terms
                rows={[
                  ['ui_project', t('ui_help_project_tasks_text')],
                  ['ui_help_task', t('ui_help_task_text')],
                  ['ui_help_task_urls', t('ui_help_task_urls_text', getBoot().maxURLs)],
                  ['ui_help_state', t('ui_help_state_text', ...states)],
                  ['ui_task_category', t('ui_help_category_text')],
                  ['ui_pins', t('ui_help_pin_text')],
                  ['ui_help_children', t('ui_help_children_text')],
                ]}
              />
            </Part>
          </>
        );
      }
      case 'page':
        return (
          <>
            <p className={LEAD}>{t('ui_help_page_text')}</p>
            <Terms
              rows={[
                ['ui_help_whole', t('ui_help_whole_text')],
                ['ui_version', t('ui_help_versions_text', getBoot().keepVersions)],
                ['ui_help_diff', t('ui_help_diff_text')],
                ['ui_theme_item', t('ui_help_theme_text')],
                ['ui_download', t('ui_help_download_text')],
                ['ui_help_safe', t('ui_help_safe_text')],
              ]}
            />
          </>
        );
      case 'settings':
        return (
          <>
            <p className={LEAD}>{t('ui_help_settings_text')}</p>
            <Terms
              rows={[
                [
                  'ui_settings_theme',
                  <>
                    <span className="block">{t('ui_settings_theme_about')}</span>
                    <span className="block">{t('ui_help_theme_text')}</span>
                  </>,
                ],
                [
                  'ui_task_mode',
                  <>
                    <span className="block">{t('ui_task_mode_about')}</span>
                    <span className="block">{t('ui_task_mode_more')}</span>
                  </>,
                ],
              ]}
            />
          </>
        );
      case 'trouble':
        return (
          <Terms
            rows={[
              ['ui_help_trouble_data', t('ui_help_trouble_data_text')],
              ['ui_help_trouble_own', t('ui_help_trouble_own_text')],
              ['ui_help_trouble_missing', t('ui_help_trouble_missing_text')],
              ['ui_help_trouble_server', t('ui_help_trouble_server_text')],
            ]}
          />
        );
      case 'templates':
      case 'parts':
      case 'themes':
        return (
          <>
            <p className={LEAD}>{t(LIST_TEXT[s])}</p>
            <ListsWhy state={state} />
            <HelpList of={s} read={state.read} />
          </>
        );
      case 'icons':
        return (
          <>
            <p className={LEAD}>{t('ui_help_icons_text')}</p>
            <ListsWhy state={state} />
            <HelpIcons read={state.read} />
          </>
        );
      case 'own':
        return (
          <>
            <p className={LEAD}>{t('ui_help_own_text')}</p>
            <HelpOwn read={state.read} />
          </>
        );
      case 'keys':
        return <HelpKeys screen={screen} mac={mac} />;
    }
  };

  return (
    <Dialog id="keys" open={open !== null} onClosed={onClosed} labelledBy="keys-title" width="wide" body="help">
      <div className="flex items-center gap-3">
        <DialogHead icon={<HelpIcon />} titleId="keys-title" title={t('ui_help')} />
        <span id="help-floe" className="ml-auto text-label text-muted narrow:hidden">
          floe {getBoot().floe}
        </span>
      </div>
      <div className="hidden narrow:block">
        <PickSelect
          id="help-pick"
          label={t('ui_help_contents')}
          value={section}
          onChange={(e) => {
            setSection(e.target.value as Section);
          }}
        >
          {SECTIONS.map((s) => (
            <option key={s} value={s}>
              {t(NAME[s])}
            </option>
          ))}
        </PickSelect>
      </div>
      <div className="-mx-6 flex h-[min(38rem,calc(94dvh-12rem))] min-h-0 border-t border-line">
        <div
          role="tablist"
          aria-orientation="vertical"
          aria-label={t('ui_help_contents')}
          className="w-56 flex-none overflow-y-auto border-r border-line bg-hover px-2.5 py-3 narrow:hidden"
        >
          {CONTENTS.map(({ group, sections }) => (
            <div key={group} className="mb-2.5 grid gap-0.5">
              <span aria-hidden="true" className="px-2.5 pt-1 pb-0.5 text-label font-semibold text-faint">
                {t(group)}
              </span>
              {sections.map(({ section: s, name }) => (
                <button
                  key={s}
                  type="button"
                  role="tab"
                  id={`help-tab-${s}`}
                  aria-selected={s === section}
                  tabIndex={s === section ? 0 : -1}
                  data-help={s}
                  onClick={() => {
                    setSection(s);
                  }}
                  onKeyDown={moveSection}
                  className={`rounded-small border-0 px-2.5 py-1.5 text-left text-small ${s === section ? 'bg-sel font-semibold text-fg' : 'bg-transparent text-muted hover:bg-sel hover:text-fg'}`}
                >
                  {t(name)}
                </button>
              ))}
            </div>
          ))}
        </div>
        <div
          ref={panels}
          data-testid="help-panels"
          className="min-h-0 min-w-0 flex-1 overflow-y-auto px-7 py-5 narrow:px-6"
        >
          {SECTIONS.map((s) => (
            <div
              key={s}
              id={`help-${s}`}
              role="tabpanel"
              aria-labelledby={`help-tab-${s}`}
              tabIndex={s === section ? 0 : undefined}
              hidden={s !== section}
              className="grid gap-4"
            >
              <h3 className="m-0 text-[1.05rem] font-bold">{t(NAME[s])}</h3>
              {s === section ? body(s) : null}
            </div>
          ))}
        </div>
      </div>
      <DialogActions>
        <DialogClose focusOnOpen />
      </DialogActions>
    </Dialog>
  );
}
