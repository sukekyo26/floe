import { useEffect, useLayoutEffect, useRef, useState } from 'react';

import { Button } from '@/components/button';
import { Grip } from '@/components/grip';
import { IconButton } from '@/components/icon-button';
import { AnswerIcon, CloseIcon, CommentIcon, PlusIcon } from '@/components/icons';
import { NoteBox } from '@/components/note-box';
import { AnswerCard } from '@/features/answers/components/answer-card';
import { AnswerConfirm } from '@/features/answers/components/answer-confirm';
import { CommentCard, NewComment } from '@/features/answers/components/comment-card';
import { TellAgent } from '@/features/answers/components/tell-agent';
import {
  askFirst,
  clampPane,
  commentsOf,
  open,
  PANE_MIN,
  paneMax,
  unconfirmAsk,
  tellAgent,
  type Answers,
  type PaneTab,
} from '@/features/answers/stores/answers';
import { usePaneShown } from '@/features/answers/hooks/use-pane-shown';
import { useStore } from '@/hooks/use-store';
import { useWindowWidth } from '@/hooks/use-window-width';
import { t } from '@/lib/t';
import { nextTab } from '@/utils/tabs';

// roomUnder pads the foot of the card's scrolled box by what the card lacks under it to come to the box's top, which a
// card near the end would not; the pad stays till the pane closes
function roomUnder(card: HTMLElement): void {
  const box = card.closest<HTMLElement>('#answers-panel');
  const last = box?.lastElementChild;
  if (!box || !last) return;
  box.style.paddingBottom = '';
  const pad = box.clientHeight - (last.getBoundingClientRect().bottom - card.getBoundingClientRect().top);
  if (pad > parseFloat(getComputedStyle(box).paddingBottom)) box.style.paddingBottom = `${String(pad)}px`;
}

// How long a card asked for stays lit
const LIT_MS = 700;

interface AnswerPaneProps {
  readonly answers: Answers;
  // answer: the page whole of the latest version is in the frame, which the pane answers
  readonly answer: boolean;
  // asked is the question the page's button asked for (askOpen), its n new at each press; null for none
  readonly asked: { id: string; n: number } | null;
  // pressed counts the presses of the bar's button (AnswerButton), each of which opens or closes the pane
  readonly pressed: number;
  // arrived is the tab of the pane a link that reached the frame opens (keepOpen), null for none: it opens there once
  // the page is read
  readonly arrived: PaneTab | null;
  // draft is the place chosen in the page to comment on (commentOpen), its n new at each choosing; null for none
  readonly draft: { pointer: string; n: number } | null;
  // onDraftDone is told the draft is sent or given up; onDraftWritten whether words are written in it
  readonly onDraftDone: () => void;
  readonly onDraftWritten: (written: boolean) => void;
  // seen counts the presses of Comments that open the pane at the comments' tab or close it: of a page with a comment
  // or one begun, or that takes none yet
  readonly seen: number;
  // onClosed is told the pane's own button closed it, for the focus to go back to the bar
  readonly onClosed: () => void;
  // choosing tells the reader is choosing a place in the page, which Add a comment (onAdd) starts and ends
  readonly choosing: boolean;
  readonly onAdd: () => void;
  // onShow brings a question into sight in the page, onPlace a place; onPane is told whether the pane is open
  readonly onShow: (id: string) => void;
  readonly onPlace: (pointer: string) => void;
  readonly onPane: (open: boolean) => void;
}

// PaneTabs is the pane's two tabs, the questions' and the comments', of a page that has both: the arrows move between
// them, as a tab list's do
function PaneTabs({
  tab,
  onTab,
  comments,
}: {
  readonly tab: PaneTab;
  readonly onTab: (to: PaneTab) => void;
  readonly comments: number;
}) {
  const tabs: { to: PaneTab; name: string }[] = [
    { to: 'answers', name: t('ui_answer_title') },
    { to: 'comments', name: comments > 0 ? t('ui_comment_count', comments) : t('ui_comment_title') },
  ];
  return (
    <div
      role="tablist"
      aria-label={t('ui_answer_tabs')}
      className="mx-4 mt-2 flex flex-none gap-0.5 self-start rounded-full bg-line p-1"
    >
      {tabs.map(({ to, name }) => (
        <button
          key={to}
          type="button"
          role="tab"
          id={`answers-tab-${to}`}
          aria-selected={tab === to}
          aria-controls="answers-panel"
          tabIndex={tab === to ? 0 : -1}
          onClick={() => {
            onTab(to);
          }}
          onKeyDown={(e) => {
            const at = tabs.findIndex((x) => x.to === tab);
            const next = tabs[nextTab(at, tabs.length, e.key)]?.to;
            if (next === undefined || next === tab) return;
            e.preventDefault();
            onTab(next);
            document.getElementById(`answers-tab-${next}`)?.focus();
          }}
          className={`inline-flex h-6.5 cursor-pointer items-center rounded-full border-0 px-3 text-small font-semibold whitespace-nowrap ${tab === to ? 'bg-frame-bg text-fg shadow-sm' : 'bg-transparent text-muted hover:text-fg'}`}
        >
          {name}
        </button>
      ))}
    </div>
  );
}

// AnswerPane is the pane of a page's questions and comments on the frame's right, outside the page's iframe, which takes
// its width (--ask), dragged by its edge; in a narrow window it is over the page under the bar. The bar's button
// (AnswerButton) opens and closes it, and a question the page's button names opens it at its card, which takes the
// focus; a place chosen in the page opens it at the comments' tab, at a new card. It is shown only for a page that asks
// something, or of comments (or that would take them, which its tab says) once there is one, or one is begun, or the
// comments are asked for; a page of both has a tab of each, titled by the one shown
export function AnswerPane({
  answers,
  answer,
  asked,
  pressed,
  arrived,
  draft,
  onDraftDone,
  onDraftWritten,
  seen,
  onClosed,
  choosing,
  onAdd,
  onShow,
  onPlace,
  onPane,
}: AnswerPaneProps) {
  const { slug, page, newer, said, error } = useStore(answers.state);
  const { side, up, narrow, shown, show } = usePaneShown(answers);
  const chosenTab = useStore(answers.tab);
  const innerWidth = useWindowWidth();
  const questions = open(page);
  const comments = commentsOf(page);
  const able = page?.commentable;
  const commentable = able === 'yes' || able === 'redraw' || able === 'large';
  const tabbed = questions.length > 0 && commentable;
  const tab: PaneTab = tabbed ? chosenTab : questions.length > 0 ? 'answers' : 'comments';
  const unconfirmFirst = (write: () => Promise<boolean>) => askFirst(answers, unconfirmAsk, write);
  // A page of comments alone shows the pane once there is one, or one is begun, or it is asked for (Comments, or a link
  // from beside the list): not of itself while there is none
  const there =
    answer &&
    (questions.length > 0 ||
      (commentable && (comments.length > 0 || draft !== null || seen > 0 || arrived === 'comments')));
  const beside = there && !narrow && side.open;
  const over = there && narrow && up;
  // Shown, the pane looks for the agent to read the answers confirmed
  useEffect(() => (beside || over ? answers.watch() : undefined), [answers, beside, over]);
  const width = clampPane(side.width, innerWidth);
  useEffect(() => {
    onPane(beside || over);
  }, [beside, over, onPane]);
  useLayoutEffect(() => {
    document.documentElement.style.setProperty('--ask', `${beside ? width : 0}px`);
  }, [beside, width]);
  useLayoutEffect(
    () => () => {
      document.documentElement.style.setProperty('--ask', '0px');
    },
    [],
  );
  // A question asked for opens the pane, and its card takes the focus once drawn: the next draw when the pane was folded.
  // Closing the pane by its own button moves the focus to the bar's button, as what was pressed is gone.
  // A question asked for while the pane answers nothing (an older version) is dropped, not kept for the latest
  const done = useRef(0);
  const toFocus = useRef<string | null>(null);
  useEffect(() => {
    if (!asked || asked.n === done.current) return;
    if (!answer) {
      done.current = asked.n;
      return;
    }
    if (!questions.some((q) => q.id === asked.id)) return;
    done.current = asked.n;
    answers.tab.set('answers');
    toFocus.current = `answer-${asked.id}`;
    if (!shown) show(true);
  }, [asked, answer, questions, shown, show, answers]);
  // A place chosen opens the pane at the comments' tab, the new card's box taking the focus
  const drafted = useRef(0);
  useEffect(() => {
    if (!draft || draft.n === drafted.current || !there) return;
    drafted.current = draft.n;
    answers.tab.set('comments');
    toFocus.current = 'comment-new_text';
    if (!shown) show(true);
  }, [draft, there, shown, show, answers]);
  const arriving = useRef(arrived);
  useEffect(() => {
    if (arriving.current === null || !there) return;
    answers.tab.set(arriving.current);
    arriving.current = null;
    if (!shown) show(true);
  }, [there, shown, show, answers]);
  // The bar's button opens the pane at its title, or closes it, the focus staying on the button; open at the comments'
  // tab, it shows the questions'
  const presses = useRef(pressed);
  useEffect(() => {
    if (pressed === presses.current) return;
    presses.current = pressed;
    if (shown && tab !== 'answers') {
      answers.tab.set('answers');
      return;
    }
    answers.tab.set('answers');
    if (!shown) toFocus.current = 'answers-title';
    show(!shown);
  }, [pressed, shown, show, tab, answers]);
  // A write refused as of an older version holds the cards: the focus goes to the button that reads the newer one
  const held = newer !== null;
  const wasHeld = useRef(held);
  useEffect(() => {
    if (held && !wasHeld.current) toFocus.current = 'answers-reread';
    wasHeld.current = held;
  }, [held]);
  // A card gone by its own button (sent, cancelled, deleted) takes the focus with it: to the card sent, else the pane's
  // title, or to the bar as the pane goes with it (a page of no question and no comment left)
  const [gone, setGone] = useState({ n: 0, sent: false });
  const still = useRef(false);
  const goneAt = useRef(0);
  useEffect(() => {
    if (gone.n === goneAt.current) return;
    goneAt.current = gone.n;
    if (!beside && !over) {
      onClosed();
      return;
    }
    const sent = gone.sent ? [...document.querySelectorAll<HTMLElement>('#answers [data-comment]')].at(-1) : undefined;
    toFocus.current = sent?.id ?? 'answers-title';
    // The card sent takes the focus where it is, the pane not scrolled: the cards above it stay in sight
    still.current = sent !== undefined;
  }, [gone, beside, over, onClosed]);
  const goneBy = (sent: boolean) => {
    setGone((was) => ({ n: was.n + 1, sent }));
  };
  // A question's card asked for comes to the pane's top, where it is lit a moment, to tell which one it is
  const unlit = useRef<(() => void) | null>(null);
  useEffect(() => {
    const to = toFocus.current === null ? null : document.getElementById(toFocus.current);
    // Kept till drawn in sight: a tab chosen with it shows at the next draw
    if (!to || to.getClientRects().length === 0) return;
    toFocus.current = null;
    const card = to.dataset['ask'] !== undefined || to.dataset['comment'] !== undefined;
    if (!still.current) {
      if (card) roomUnder(to);
      to.scrollIntoView({ block: card ? 'start' : 'nearest' });
    }
    still.current = false;
    to.focus({ preventScroll: true });
    if (!card) return;
    unlit.current?.();
    to.dataset['lit'] = 'true';
    const timer = setTimeout(() => {
      delete to.dataset['lit'];
    }, LIT_MS);
    unlit.current = () => {
      clearTimeout(timer);
      delete to.dataset['lit'];
    };
  });
  // Comments, once there is a comment or one is begun, opens the pane at the comments' tab, or closes it, the focus
  // staying on it (seen at the draw before the press: the first press of a page of no comment draws the pane it opens)
  const seenAt = useRef(seen);
  const wasDrawn = useRef(false);
  useEffect(() => {
    if (seen === seenAt.current || !there) return;
    seenAt.current = seen;
    if (wasDrawn.current && tab === 'comments') {
      show(false);
      return;
    }
    answers.tab.set('comments');
    toFocus.current = 'answers-title';
    show(true);
  }, [seen, there, show, tab, answers]);
  useEffect(() => {
    wasDrawn.current = beside || over;
  });
  const close = () => {
    show(false);
    onClosed();
  };
  if (!beside && !over) return null;
  return (
    <>
      <Grip
        id="answers-grip"
        label={t('ui_answer_width')}
        controls="answers"
        from="right"
        at={innerWidth - width}
        width={width}
        min={PANE_MIN}
        max={paneMax(innerWidth)}
        hidden={!beside}
        onSet={(w) => {
          answers.pane.setWidth(clampPane(w, innerWidth));
        }}
        onKeep={answers.pane.keep}
      />
      <aside
        id="answers"
        aria-labelledby="answers-title"
        className={`fixed top-bar right-0 bottom-0 z-2 flex flex-col border-line bg-bg print:hidden ${over ? 'left-0' : 'border-l'}`}
        style={over ? undefined : { width }}
      >
        {/* On the line of the tag line beside it: as that line, 4px over the close button's height, under the bar's
            line, which lies over the pane's first pixel (top-bar) and above the tag line */}
        <div className="mt-px flex flex-none items-center gap-2 px-4 pt-1">
          <h2
            id="answers-title"
            tabIndex={-1}
            className="m-0 flex flex-1 items-center gap-1.5 text-body font-bold text-fg focus-visible:outline-2 focus-visible:outline-new [&_svg]:size-4"
          >
            {tab === 'answers' ? <AnswerIcon /> : <CommentIcon />}
            {t(tab === 'answers' ? 'ui_answer_title' : 'ui_comment_title')}
          </h2>
          <IconButton id="answers-hide" label={t('ui_answer_hide')} expanded controls="answers" onClick={close}>
            <CloseIcon />
          </IconButton>
        </div>
        {tabbed ? (
          <PaneTabs
            tab={tab}
            comments={comments.length}
            onTab={(to) => {
              answers.tab.set(to);
            }}
          />
        ) : null}
        {/* Over the cards, kept in sight as they scroll */}
        {page && tab === 'answers' ? (
          <AnswerConfirm page={page} slug={slug} held={newer !== null} onConfirm={() => answers.confirm()} />
        ) : null}
        <div
          id="answers-panel"
          role={tabbed ? 'tabpanel' : undefined}
          aria-labelledby={tabbed ? `answers-tab-${tab}` : undefined}
          className="grid min-h-0 flex-1 content-start gap-3 overflow-y-auto px-4 pt-2 pb-4"
        >
          {newer ? (
            <NoteBox
              id="answers-newer"
              tone="warning"
              unmarked
              action={
                <Button
                  id="answers-reread"
                  onClick={() => {
                    toFocus.current = 'answers-title';
                    answers.reread();
                  }}
                >
                  {t('ui_answer_reread')}
                </Button>
              }
            >
              {t('ui_answer_newer', newer.version)}
            </NoteBox>
          ) : null}
          {/* Both tabs stay drawn, so that what is written and not sent stays as the other is shown */}
          <div hidden={tab !== 'comments'} className="contents">
            {able === 'redraw' || able === 'large' ? (
              <NoteBox id="comments-cannot" tone="info" unmarked>
                {t(able === 'redraw' ? 'ui_comment_redraw' : 'ui_comment_large')}
              </NoteBox>
            ) : null}
            {able === 'yes' ? (
              <div className="flex">
                <Button id="comments-add" adds pressed={choosing} onClick={onAdd}>
                  <PlusIcon />
                  {t('ui_comment_add')}
                </Button>
              </div>
            ) : null}
            {tellAgent(page) ? (
              <p id="comments-tell" className="m-0 text-small text-muted">
                {t('ui_answer_state_tell')}
                <br />
                <TellAgent id="comments-say" slug={slug} comment />
              </p>
            ) : null}
            {able === 'yes' && comments.length === 0 && !draft ? (
              <p id="comments-none" className="m-0 text-small text-muted">
                {t('ui_comment_none')}
              </p>
            ) : null}
            {comments.map((c) => (
              <CommentCard
                key={c.id}
                c={c}
                held={newer !== null}
                onDelete={async () => {
                  const deleted = await answers.uncomment(c.id);
                  if (deleted) goneBy(false);
                  return deleted;
                }}
                onShow={() => {
                  if (over) close();
                  onPlace(c.pointer);
                }}
              />
            ))}
            {draft ? (
              <NewComment
                // Kept by its place, its words stay while a newer version is read again
                key={draft.pointer}
                pointer={draft.pointer}
                place={answers.place}
                held={newer !== null}
                onSend={async (text) => {
                  const sent = await answers.comment(draft.pointer, text);
                  if (sent) {
                    onDraftDone();
                    goneBy(true);
                  }
                  return sent;
                }}
                onCancel={() => {
                  onDraftDone();
                  goneBy(false);
                }}
                onWritten={onDraftWritten}
                onShow={() => {
                  if (over) close();
                  onPlace(draft.pointer);
                }}
              />
            ) : null}
          </div>
          <div hidden={tab !== 'answers'} className="contents">
            {questions.map((q) => (
              <AnswerCard
                // A card is kept, with what is picked and written and not sent, while the words ask.Words holds stay:
                // a newer version that changed them starts it empty. Keep the two alike
                key={JSON.stringify([q.id, q.question, q.options, q.many])}
                q={q}
                held={newer !== null}
                onPick={(picked, text) => unconfirmFirst(() => answers.pick(q.id, picked, text))}
                onClear={() => unconfirmFirst(() => answers.clear(q.id))}
                onQuery={(text) => unconfirmFirst(() => answers.query(q.id, text))}
                onUnquery={() => unconfirmFirst(() => answers.unquery(q.id))}
                onShow={() => {
                  // Over the page, the pane closes for the question to be seen
                  if (over) close();
                  onShow(q.id);
                }}
              />
            ))}
          </div>
          <NoteBox id="answers-error" tone="error" alert hidden={!error}>
            {error ? said : ''}
          </NoteBox>
          {/* What a write did is read out alone: the pill shows it */}
          <p id="answers-said" aria-live="polite" className="sr-only">
            {error ? '' : said}
          </p>
        </div>
      </aside>
    </>
  );
}
