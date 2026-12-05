import { useLayoutEffect, useRef, useState, type ReactNode } from 'react';

import { Button } from '@/components/button';
import { Dialog, DialogActions, DialogClose } from '@/components/dialog';
import { NoteBox } from '@/components/note-box';
import { OwnMistakes } from '@/components/own-mistakes';
import { SAMPLE_GRID } from '@/components/sample-card';
import { AnswerIcon, BackChevronIcon, ChevronIcon, SettingsIcon, TaskModeIcon, ThemeIcon } from '@/components/icons';
import { ThemeCard } from '@/features/settings/components/theme-card';
import { themeWrites as pageWrites, type ThemeWrites } from '@/features/settings/stores/choose-theme';
import { settings as pageSettings, type Settings } from '@/features/settings/stores/settings';
import { pageShown, settingsView, themeCards, type Now, type Panel } from '@/features/settings/utils/settings-view';
import { useHold } from '@/hooks/use-hold';
import { useMovedOverlay } from '@/hooks/use-moved-overlay';
import { useShrink } from '@/hooks/use-shrink';
import { useStore } from '@/hooks/use-store';
import { Checkbox, Radio } from '@/components/check';
import { t } from '@/lib/t';
import type { FocusBack } from '@/types/focus';
import type { MessageKey } from '@/types/messages.gen';
import type { Page } from '@/types/page';

// What the settings are opened for: the settings' list (page null, from the bar), or a page's themes (from its menu,
// the focus going back by back)
export interface SettingsTarget {
  page: Page | null;
  back: FocusBack | null;
}

interface SettingsDialogProps {
  // target is null while closed
  readonly target: SettingsTarget | null;
  readonly onClosed: () => void;
  readonly settings?: Settings;
  readonly writes?: ThemeWrites;
}

const ITEM =
  'flex min-h-18 cursor-pointer items-center gap-3.5 rounded-menu border border-line bg-frame-bg px-4 py-3.5 text-left text-fg shadow-sm hover:border-faint hover:bg-hover [&>svg]:size-4.5 [&>svg]:flex-none [&>svg]:text-muted';
const DOT = 'grid size-9.5 flex-none place-items-center rounded-full bg-subtle [&_svg]:size-4.5';
// The list's parts: their icon, name and what they are
const ITEMS = {
  theme: { icon: <ThemeIcon />, title: 'ui_settings_theme', about: 'ui_settings_theme_about' },
  mode: { icon: <TaskModeIcon />, title: 'ui_task_mode', about: 'ui_task_mode_about' },
  answers: { icon: <AnswerIcon />, title: 'ui_wait_answers', about: 'ui_wait_answers_about' },
} as const;
// The list's groups, each under its heading, and their parts in order
const GROUPS = [
  { title: 'ui_settings_group_theme', parts: ['theme'] },
  { title: 'ui_settings_group_page', parts: ['answers'] },
  { title: 'ui_settings_group_task', parts: ['mode'] },
] as const;
// said is a value of the list in words: '' while read and — when it cannot be, as they are
const said = (now: MessageKey | '—' | ''): string => (now === '—' || now === '' ? now : t(now));

// mistaken says the cards' line is a mistake, said in a box of its own (NowMistake) instead
const mistaken = (now: Now): boolean =>
  now.kind === 'failed' || now.kind === 'ownBroken' || now.kind === 'settingsBroken';

const WHAT = 'grid min-w-0 flex-1 gap-0.5 [&_b]:text-body [&_small]:text-small [&_small]:text-muted';

// Choice is a choice of the settings' parts, a box of its control and its words: its name in <b>, more in <span> and
// <small>
function Choice({
  id,
  hidden,
  control,
  children,
}: {
  readonly id?: string;
  readonly hidden?: boolean;
  readonly control: ReactNode;
  readonly children: ReactNode;
}) {
  return (
    <label
      id={id}
      hidden={hidden}
      className="flex cursor-pointer items-start gap-3 rounded-menu border border-line bg-frame-bg px-4 py-3.5"
    >
      {control}
      <span className={WHAT}>{children}</span>
    </label>
  );
}

// NowMistake is why there are no cards, or that settings.json cannot be read: one's own mistakes in the cards' place,
// in a box that shrinks and scrolls, so that many keep the buttons in the modal
function NowMistake({ now }: { readonly now: Now }) {
  switch (now.kind) {
    case 'failed':
      return <NoteBox tone="error">{now.why}</NoteBox>;
    case 'settingsBroken':
      return <NoteBox tone="error">{t('ui_theme_settings_broken')}</NoteBox>;
    case 'ownBroken':
      return (
        <div className="min-h-0 shrink overflow-auto">
          <OwnMistakes drawing={now.drawing} title="ui_theme_own_broken" />
        </div>
      );
    default:
      return null;
  }
}

// NowLine is the line over the cards: what the theme is now
function NowLine({ now }: { readonly now: Now }) {
  const gone = <span className="font-semibold text-danger">{t('ui_theme_gone')}</span>;
  switch (now.kind) {
    // Nothing is read yet, or a mistake says it in its box (NowMistake)
    case 'reading':
    case 'failed':
    case 'ownBroken':
    case 'settingsBroken':
      return null;
    case 'now':
      return (
        <>
          {t('ui_theme_now_label')}
          <b className="text-fg">{now.name}</b>
        </>
      );
    case 'gone':
      return (
        <>
          {t('ui_theme_now_label')}
          <b className="text-fg">{now.name}</b> {gone}
          {t('ui_theme_gone_more')}
        </>
      );
    case 'pageMore':
      return <>{t('ui_theme_page_more')}</>;
    case 'pickedGone':
      return (
        <>
          {t('ui_theme_picked_label')}
          <b className="text-fg">{now.name}</b> {gone}
          {t('ui_theme_picked_more')}
        </>
      );
  }
}

// SettingsDialog is the settings: opened on their list (the default theme, the task mode), a part gone into and back,
// or a page's themes alone. While open, the page's toasts are in it (useMovedOverlay), which say what came of a save
export function SettingsDialog({
  target,
  onClosed,
  settings = pageSettings,
  writes = pageWrites,
}: SettingsDialogProps) {
  const hold = useHold();
  const { read, failed } = useStore(settings.state);
  const [panel, setPanel] = useState<Panel>('list');
  const [seen, setSeen] = useState<SettingsTarget | null>(null);
  const [kept, setKept] = useState<Page | null>(null);
  const page = pageShown(kept, target);
  const [back, setBack] = useState<FocusBack | null>(null);
  // The card chosen and the task mode checked, as the person left them, drawn anew from each read
  const [choice, setChoice] = useState<{ of: unknown; name: string | null }>({ of: null, name: null });
  const [modeOn, setModeOn] = useState<{ of: unknown; on: boolean }>({ of: null, on: false });
  const [waitOn, setWaitOn] = useState<{ of: unknown; on: boolean }>({ of: null, on: false });
  // Where the focus goes once a part is drawn: its heading, or the list's row of the part it came from
  const focusTo = useRef<Panel | 'title' | null>(null);
  const title = useRef<HTMLHeadingElement>(null);
  const list = useRef<HTMLDivElement>(null);
  const grid = useRef<HTMLDivElement>(null);
  const toastBox = useRef<HTMLDivElement>(null);
  if (target !== seen) {
    setSeen(target);
    setKept(page);
    if (target) {
      setPanel(target.page ? 'theme' : 'list');
      setBack(() => target.back);
    }
  }
  // Read anew each opening, before it is drawn (a layout effect: the last opening's page and cards never show), once
  // (StrictMode's second run is the same opening, asking again harmlessly)
  useLayoutEffect(() => {
    if (target) void settings.open();
  }, [target, settings]);
  const open = target !== null;
  useMovedOverlay(open, { toasts: toastBox });
  const view = settingsView(panel, page !== null, read, failed, t('ui_settings_broken'));
  const cards = themeCards(read, failed, page ? (page.theme ?? '') : null);
  if (choice.of !== read) setChoice({ of: read, name: cards.checked });
  if (modeOn.of !== read) setModeOn({ of: read, on: Boolean(read?.taskMode) });
  if (waitOn.of !== read) setWaitOn({ of: read, on: Boolean(read?.waitAnswers) });
  useShrink(grid, read);

  useLayoutEffect(() => {
    const to = focusTo.current;
    focusTo.current = null;
    if (to === 'title') title.current?.focus();
    else if (to) list.current?.querySelector<HTMLElement>(`[data-panel="${to}"]`)?.focus();
  }, [panel]);
  // A part gone into, its heading focused; back to the list, the row of the part it came from
  const goTo = (next: Panel) => {
    focusTo.current = next === 'list' ? panel : 'title';
    // The task mode's part shows the mode as read, a check left unsaved gone
    if (next === 'mode') setModeOn({ of: read, on: Boolean(read?.taskMode) });
    if (next === 'answers') setWaitOn({ of: read, on: Boolean(read?.waitAnswers) });
    setPanel(next);
  };

  return (
    <Dialog
      id="settings"
      open={open}
      onClosed={onClosed}
      afterClose={() => back?.() ?? false}
      hold={hold}
      labelledBy="settings-title"
      width={panel === 'theme' ? 'wide' : 'mid'}
      body="fill"
      panel={panel}
    >
      <form
        id="settings-form"
        className="flex min-h-0 flex-col gap-4"
        onSubmit={(e) => {
          e.preventDefault();
          if (panel === 'answers') {
            void writes.saveWaitAnswers({
              on: waitOn.on,
              whileHeld: hold.whileHeld,
              saved: () => {
                settings.saved({ waitAnswers: waitOn.on });
                goTo('list');
              },
            });
            return;
          }
          if (panel === 'mode') {
            void writes.saveTaskMode({
              on: modeOn.on,
              whileHeld: hold.whileHeld,
              saved: () => {
                settings.saved({ taskMode: modeOn.on });
                goTo('list');
              },
            });
            return;
          }
          if (choice.name === null) return;
          const theme = choice.name;
          void writes
            .chooseTheme({
              page,
              theme,
              whileHeld: hold.whileHeld,
              saved: () => {
                settings.saved({ default: theme });
                goTo('list');
              },
            })
            .then((done) => {
              if (page && done.ran && !done.why) onClosed();
            });
        }}
      >
        <button
          type="button"
          id="settings-back"
          aria-label={t('ui_settings_back')}
          hidden={!view.back}
          onClick={() => {
            goTo('list');
          }}
          className="inline-flex items-center gap-0.75 self-start border-0 bg-transparent p-0 text-small text-muted hover:text-fg [&>svg]:size-3.5"
        >
          <BackChevronIcon />
          {t('ui_settings')}
        </button>
        <div data-testid="modal-head" className="flex items-center gap-3.25">
          <span className="grid size-9.5 flex-none place-items-center rounded-full bg-sel p-2.25 text-fg [&_svg]:size-5">
            <ThemeIcon testid="page-icon" hidden={!page} />
            <SettingsIcon testid="settings-icon" hidden={page !== null} />
          </span>
          <div>
            <h2
              id="settings-title"
              ref={title}
              tabIndex={-1}
              className="m-0 text-[1.05rem] leading-[1.3] font-bold tracking-[-0.01em] focus:outline-none"
            >
              {t(view.title)}
            </h2>
            <p id="theme-page" data-testid="lead" hidden={!page} className="mt-0.5 mb-0 text-small text-muted">
              {page?.title ?? ''}
            </p>
          </div>
        </div>
        <NoteBox id="settings-broken" tone="error" hidden={view.broken === null}>
          {view.broken}
        </NoteBox>
        <div id="settings-list" ref={list} hidden={!view.list} className="grid gap-5">
          {GROUPS.map((group) => (
            <section key={group.title} className="grid gap-2.5">
              <h3 className="m-0 text-small font-semibold text-muted">{t(group.title)}</h3>
              {group.parts.map((part) => (
                <button
                  key={part}
                  type="button"
                  data-testid="settings-item"
                  data-panel={part}
                  onClick={() => {
                    goTo(part);
                  }}
                  className={ITEM}
                >
                  <span className={DOT}>{ITEMS[part].icon}</span>
                  <span className={WHAT}>
                    <b>
                      {t(ITEMS[part].title)}
                      {t('ui_settings_value_sep')}
                      <span id={`settings-${part === 'theme' ? 'theme' : part}-now`}>
                        {part === 'theme' ? view.themeNow : said(part === 'mode' ? view.modeNow : view.answersNow)}
                      </span>
                    </b>
                    <small>{t(ITEMS[part].about)}</small>
                  </span>
                  <ChevronIcon />
                </button>
              ))}
            </section>
          ))}
        </div>
        {/* The default theme is for the pages stored from now on alone: said over the cards, as its name was read as all
            the pages' */}
        <NoteBox id="theme-keep" hidden={!view.themes || page !== null} title={t('ui_theme_keep')}>
          {t('ui_theme_keep_more')}
        </NoteBox>
        <p id="theme-now" hidden={!view.themes || mistaken(cards.now)} className="m-0 text-small text-muted">
          <NowLine now={cards.now} />
        </p>
        {view.themes ? <NowMistake now={cards.now} /> : null}
        <div
          id="theme-grid"
          ref={grid}
          role="radiogroup"
          aria-labelledby="settings-title"
          hidden={!view.themes || cards.now.kind === 'ownBroken'}
          className={`-m-1 min-h-0 shrink overflow-auto p-1 ${SAMPLE_GRID} max-[600px]:grid-cols-2 max-[600px]:gap-2.5`}
        >
          {/* Closed, no card: the samples' frames are taken away with them */}
          {(open ? cards.cards : []).map((card) => (
            <ThemeCard
              key={card.name}
              card={card}
              checked={choice.name === card.name}
              onPick={() => {
                setChoice({ of: read, name: card.name });
              }}
            />
          ))}
        </div>
        <Choice
          id="settings-mode"
          hidden={!view.mode}
          control={
            <Checkbox
              id="task-mode"
              checked={modeOn.on}
              onChange={(on) => {
                setModeOn({ of: read, on });
              }}
              place="mt-0.5"
            />
          }
        >
          <b>{t('ui_task_mode')}</b>
          <span>{t('ui_task_mode_about')}</span>
          <small>{t('ui_task_mode_more')}</small>
        </Choice>
        {/* Drawn in its part alone: its radios are not the theme cards' */}
        {view.answers ? (
          <fieldset id="settings-answers" className="m-0 grid gap-2.5 border-0 p-0">
            <legend className="sr-only">{t('ui_wait_answers')}</legend>
            {([true, false] as const).map((on) => (
              <Choice
                key={String(on)}
                control={
                  <Radio
                    name="wait-answers"
                    value={on ? 'wait' : 'tell'}
                    checked={waitOn.on === on}
                    onChange={() => {
                      setWaitOn({ of: read, on });
                    }}
                    place="mt-0.5"
                  />
                }
              >
                <b>{t(on ? 'ui_wait_answers_wait' : 'ui_wait_answers_tell')}</b>
                <span>{t(on ? 'ui_wait_answers_wait_about' : 'ui_wait_answers_tell_about')}</span>
              </Choice>
            ))}
            <p className="m-0 text-small text-muted">{t('ui_wait_answers_more')}</p>
          </fieldset>
        ) : null}
        <DialogActions>
          <DialogClose words={view.close} />
          <Button id="theme-choose" kind="primary" type="submit" hidden={!view.themes} disabled={choice.name === null}>
            {t('ui_select')}
          </Button>
          <Button
            id="mode-save"
            kind="primary"
            type="submit"
            hidden={!view.mode && !view.answers}
            disabled={!view.modeSaves}
          >
            {t('ui_save')}
          </Button>
        </DialogActions>
      </form>
      {/* The page's toasts, while open */}
      <div ref={toastBox} className="contents" />
    </Dialog>
  );
}
