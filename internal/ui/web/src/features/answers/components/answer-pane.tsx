import { useEffect, useLayoutEffect, useRef } from 'react';

import { Button } from '@/components/button';
import { Grip } from '@/components/grip';
import { IconButton } from '@/components/icon-button';
import { AnswerIcon, CloseIcon } from '@/components/icons';
import { NoteBox } from '@/components/note-box';
import { AnswerCard } from '@/features/answers/components/answer-card';
import { AnswerConfirm } from '@/features/answers/components/answer-confirm';
import {
  askFirst,
  clampPane,
  open,
  PANE_MIN,
  paneMax,
  unconfirmAsk,
  type Answers,
} from '@/features/answers/stores/answers';
import { useMedia } from '@/hooks/use-media';
import { useStore } from '@/hooks/use-store';
import { useWindowWidth } from '@/hooks/use-window-width';
import { ONE_COLUMN } from '@/lib/platform';
import { t } from '@/lib/t';

// roomUnder pads the foot of the card's scrolled box by what the card lacks under it to come to the box's top, which a
// card near the end would not; the pad stays till the pane closes
function roomUnder(card: HTMLElement): void {
  const box = card.parentElement;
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
  // arrived tells the frame was reached by a link that opens the pane (keepOpen): it opens once its questions are read
  readonly arrived: boolean;
  // onShow brings a question into sight in the page; onPane is told whether the pane is open
  readonly onShow: (id: string) => void;
  readonly onPane: (open: boolean) => void;
}

// AnswerPane is the pane of a page's questions on the frame's right, outside the page's iframe, which takes its width
// (--ask), dragged by its edge; in a narrow window it is over the page under the bar. The bar's button (AnswerButton)
// opens and closes it, and a question the page's button names opens it at its card, which takes the focus. It is shown
// only for a page that asks something
export function AnswerPane({ answers, answer, asked, pressed, arrived, onShow, onPane }: AnswerPaneProps) {
  const { slug, page, newer, said, error } = useStore(answers.state);
  const side = useStore(answers.pane.side());
  const narrow = useMedia(ONE_COLUMN);
  const innerWidth = useWindowWidth();
  const up = useStore(answers.up);
  const questions = open(page);
  const unconfirmFirst = (write: () => Promise<boolean>) => askFirst(answers, unconfirmAsk, write);
  const there = answer && questions.length > 0;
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
    toFocus.current = `answer-${asked.id}`;
    if (narrow) answers.up.set(true);
    else if (!side.open) answers.fold(false);
  }, [asked, answer, questions, narrow, side.open, answers]);
  const arriving = useRef(arrived);
  useEffect(() => {
    if (!arriving.current || !there) return;
    arriving.current = false;
    if (narrow) answers.up.set(true);
    else if (!side.open) answers.fold(false);
  }, [there, narrow, side.open, answers]);
  // The bar's button opens the pane at its title, or closes it, the focus staying on the button
  const presses = useRef(pressed);
  useEffect(() => {
    if (pressed === presses.current) return;
    presses.current = pressed;
    const shown = narrow ? up : side.open;
    if (!shown) toFocus.current = 'answers-title';
    if (narrow) answers.up.set(!shown);
    else answers.fold(shown);
  }, [pressed, narrow, up, side.open, answers]);
  // A write refused as of an older version holds the cards: the focus goes to the button that reads the newer one
  const held = newer !== null;
  const wasHeld = useRef(held);
  useEffect(() => {
    if (held && !wasHeld.current) toFocus.current = 'answers-reread';
    wasHeld.current = held;
  }, [held]);
  // A question's card asked for comes to the pane's top, where it is lit a moment, to tell which one it is
  const unlit = useRef<(() => void) | null>(null);
  useEffect(() => {
    const to = toFocus.current === null ? null : document.getElementById(toFocus.current);
    if (!to) return;
    toFocus.current = null;
    const card = to.dataset['ask'] !== undefined;
    if (card) roomUnder(to);
    to.scrollIntoView({ block: card ? 'start' : 'nearest' });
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
  const close = () => {
    toFocus.current = 'answers-show';
    if (narrow) answers.up.set(false);
    else answers.fold(true);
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
            <AnswerIcon />
            {t('ui_answer_title')}
          </h2>
          <IconButton id="answers-hide" label={t('ui_answer_hide')} expanded controls="answers" onClick={close}>
            <CloseIcon />
          </IconButton>
        </div>
        {/* Over the cards, kept in sight as they scroll */}
        {page ? (
          <AnswerConfirm page={page} slug={slug} held={newer !== null} onConfirm={() => answers.confirm()} />
        ) : null}
        <div className="grid min-h-0 flex-1 content-start gap-3 overflow-y-auto px-4 pt-2 pb-4">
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
