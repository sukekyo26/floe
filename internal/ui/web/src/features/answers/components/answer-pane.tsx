import { useEffect, useLayoutEffect, useRef } from 'react';

import { Button } from '@/components/button';
import { IconButton } from '@/components/icon-button';
import { CloseIcon } from '@/components/icons';
import { NoteBox } from '@/components/note-box';
import { AnswerCard } from '@/features/answers/components/answer-card';
import { AnswerStrip } from '@/features/answers/components/answer-strip';
import { answered, open, type Answers } from '@/features/answers/stores/answers';
import { useMedia } from '@/hooks/use-media';
import { useStore } from '@/hooks/use-store';
import { ONE_COLUMN } from '@/lib/platform';
import { t } from '@/lib/t';

// The pane's width beside the page, which it takes of the page (--ask)
const WIDTH = 340;

interface AnswerPaneProps {
  readonly answers: Answers;
  // answer: the page whole of the latest version is in the frame; latest: an older version or a diff is, which tells
  // in a line that the latest is answered; none: no page
  readonly mode: 'answer' | 'latest' | 'none';
  // asked is the question the page's button asked for (askOpen), its n new at each press; null for none
  readonly asked: { id: string; n: number } | null;
  // onShow brings a question into sight in the page
  readonly onShow: (id: string) => void;
}

// AnswerPane is the pane of a page's questions on the frame's right, outside the page's iframe, which takes its width
// (--ask): folded, or in a narrow window, a strip under the page opens it, there over the page from below. A question
// the page's button names opens it at its card, which takes the focus. It is shown only for a page that asks something
export function AnswerPane({ answers, mode, asked, onShow }: AnswerPaneProps) {
  const { page, newer, said, error } = useStore(answers.state);
  const folded = useStore(answers.folded);
  const narrow = useMedia(ONE_COLUMN);
  const up = useStore(answers.up);
  const questions = open(page);
  const there = mode === 'answer' && questions.length > 0;
  const beside = there && !narrow && !folded;
  const over = there && narrow && up;
  useLayoutEffect(() => {
    document.documentElement.style.setProperty('--ask', `${beside ? WIDTH : 0}px`);
  }, [beside]);
  useLayoutEffect(
    () => () => {
      document.documentElement.style.setProperty('--ask', '0px');
    },
    [],
  );
  // A question asked for opens the pane, and its card takes the focus once drawn: the next draw when the pane was folded.
  // Opening and folding the pane move the focus to its title and to the strip's button, as what was pressed is gone.
  // A question asked for while the pane answers nothing (an older version) is dropped, not kept for the latest
  const done = useRef(0);
  const toFocus = useRef<string | null>(null);
  useEffect(() => {
    if (!asked || asked.n === done.current) return;
    if (mode !== 'answer') {
      done.current = asked.n;
      return;
    }
    if (!questions.some((q) => q.id === asked.id)) return;
    done.current = asked.n;
    toFocus.current = `answer-${asked.id}`;
    if (narrow) answers.up.set(true);
    else if (folded) answers.fold(false);
  }, [asked, mode, questions, narrow, folded, answers]);
  // A write refused as of an older version holds the cards: the focus goes to the button that reads the newer one
  const held = newer !== null;
  const wasHeld = useRef(held);
  useEffect(() => {
    if (held && !wasHeld.current) toFocus.current = 'answers-reread';
    wasHeld.current = held;
  }, [held]);
  useEffect(() => {
    const to = toFocus.current === null ? null : document.getElementById(toFocus.current);
    if (!to) return;
    toFocus.current = null;
    to.scrollIntoView({ block: 'nearest' });
    to.focus();
  });
  const show = (to: boolean) => {
    toFocus.current = to ? 'answers-title' : 'answer-strip-open';
    if (narrow) answers.up.set(to);
    else answers.fold(!to);
  };
  if (mode === 'latest' && questions.length > 0)
    return (
      <p id="answers-latest" className="m-0 border-t border-line bg-panel px-4 py-2 text-small text-muted print:hidden">
        {t('ui_answer_latest')}
      </p>
    );
  if (!there) return null;
  const count = answered(questions);
  const strip = (
    <AnswerStrip
      id="answer-strip"
      count={questions.length}
      answered={count}
      controls="answers"
      onOpen={() => {
        show(true);
      }}
    />
  );
  if (!beside && !over) return <div className="border-t border-line">{strip}</div>;
  return (
    <aside
      id="answers"
      aria-labelledby="answers-title"
      className={`fixed right-0 bottom-0 z-2 flex flex-col border-line bg-bg print:hidden ${over ? 'left-0 max-h-[80vh] rounded-t-corner border-t shadow-lg' : 'top-bar border-l'}`}
      style={over ? undefined : { width: WIDTH }}
    >
      <div className="flex flex-none items-center gap-2 px-4 pt-3 pb-2">
        <h2
          id="answers-title"
          tabIndex={-1}
          className="m-0 flex-1 text-body font-bold text-fg focus-visible:outline-2 focus-visible:outline-new"
        >
          {t('ui_answer_title')}
        </h2>
        <span id="answers-answered" className="text-label text-muted">
          {t('ui_answer_answered', count, questions.length)}
        </span>
        <IconButton
          id="answers-hide"
          label={t('ui_answer_hide')}
          expanded
          controls="answers"
          onClick={() => {
            show(false);
          }}
        >
          <CloseIcon />
        </IconButton>
      </div>
      <div className="grid min-h-0 flex-1 content-start gap-3 overflow-y-auto px-4 pb-4">
        {newer ? (
          <div id="answers-newer" className="grid gap-2 rounded-small bg-chg-soft px-3 py-2 text-small text-chg">
            <p className="m-0">{t('ui_answer_newer', newer.version)}</p>
            <Button
              id="answers-reread"
              onClick={() => {
                toFocus.current = 'answers-title';
                answers.reread();
              }}
            >
              {t('ui_answer_reread')}
            </Button>
          </div>
        ) : null}
        {questions.map((q) => (
          <AnswerCard
            key={`${String(page?.version)}:${q.id}`}
            q={q}
            held={newer !== null}
            onPick={(picked) => answers.pick(q.id, picked)}
            onClear={() => answers.clear(q.id)}
            onShow={() => {
              onShow(q.id);
            }}
          />
        ))}
        <NoteBox id="answers-error" tone="mistake" alert hidden={!error}>
          {error ? said : ''}
        </NoteBox>
        {/* What a write did is read out alone: the pill shows it */}
        <p id="answers-said" aria-live="polite" className="sr-only">
          {error ? '' : said}
        </p>
        <p className="m-0 text-label text-muted">{t('ui_answer_foot')}</p>
      </div>
    </aside>
  );
}
