import { useRef, useState } from 'react';

import { Button } from '@/components/button';
import type { Question } from '@/features/answers/stores/answers';
import { t } from '@/lib/t';
import { LINK_LOOK } from '@/components/text-link';
import { pressOnce } from '@/stores/press-once';

interface AnswerCardProps {
  readonly q: Question;
  // held: the page has a newer version than the one read, answered once it is read again
  readonly held: boolean;
  readonly onPick: (picked: number[]) => Promise<boolean>;
  readonly onClear: () => Promise<boolean>;
  // onShow brings the question into sight in the page; left out where the page is not beside
  readonly onShow?: (() => void) | undefined;
}

// picked is the indexes of the options an answer picked, of the question as it is (none for one stale)
const pickedOf = (q: Question): number[] =>
  q.answer && !q.answer.stale ? q.answer.picked.map((p) => q.options.indexOf(p)).filter((i) => i >= 0) : [];

// AnswerCard is one question in the pane: its options to pick one of or to check, kept once its button is pressed, or
// OK alone, kept as pressed and not pressed again till cleared; a pill by the question once answered, to clear; an answer to the question as it was, to answer again. The
// question's and options' words are text, never HTML. A press that takes its button away or disables it leaves the
// focus on the card, not on the page's body
export function AnswerCard({ q, held, onPick, onClear, onShow }: AnswerCardProps) {
  const sent = pickedOf(q);
  const [checks, setChecks] = useState<number[] | null>(null);
  const card = useRef<HTMLElement>(null);
  const settle = () => {
    card.current?.focus({ preventScroll: true });
  };
  const checked = checks ?? sent;
  const press = (to: string, act: () => Promise<void>) => {
    void pressOnce(`answer:${q.id}`, to, act);
  };
  const choose = (i: number) => {
    if (!q.many) setChecks([i]);
    else setChecks(checked.includes(i) ? checked.filter((x) => x !== i) : [...checked, i].sort((a, b) => a - b));
  };
  // What is picked and not sent yet: the button saves it, and the answer kept stays till then
  const changed = checked.length > 0 && checked.join(',') !== sent.join(',');
  const legend = `ask-${q.id}-q`;
  const answered = q.answer && !q.answer.stale ? q.answer : null;
  const row =
    'flex cursor-pointer items-center gap-2 rounded-small border px-2.5 py-1.5 text-small has-checked:border-new has-checked:bg-new-soft has-disabled:cursor-progress';
  return (
    <section
      ref={card}
      id={`answer-${q.id}`}
      data-ask={q.id}
      data-answered={answered ? 'true' : 'false'}
      data-changed={changed ? 'true' : undefined}
      data-stale={q.answer?.stale ? 'true' : undefined}
      aria-labelledby={legend}
      tabIndex={-1}
      className="scroll-mt-3 rounded-menu border border-line bg-panel p-3 transition-[border-color,box-shadow] duration-500 focus-visible:outline-2 focus-visible:outline-new data-lit:border-new data-lit:ring-2 data-lit:ring-new"
    >
      <fieldset disabled={held} className="m-0 grid min-w-0 gap-2 border-0 p-0">
        {/* The legend holds the pill of the answer, so that whether the question is answered is read with it */}
        <legend id={legend} className="mb-1 flex w-full flex-wrap items-start gap-x-2 gap-y-1.5 p-0">
          <span className="min-w-[12em] flex-1 text-small font-bold text-fg">
            <span className="me-1 font-mono text-new">Q{q.number}</span>
            {q.shown.question}
          </span>
          {answered ? (
            <span data-done className="flex-none rounded-full bg-good-soft px-2 text-label font-bold text-good-ink">
              {t('ui_answer_done')}
            </span>
          ) : null}
          {q.answer?.stale ? (
            <span data-stale-note className="rounded-small bg-chg-soft px-2.5 py-1.5 text-small text-chg">
              {q.answer.picked.length === 0
                ? t('ui_answer_stale_ok', q.answer.version)
                : t('ui_answer_stale', q.answer.version, q.answer.picked.join(' / '))}
            </span>
          ) : null}
        </legend>
        {q.options.map((option, i) => {
          const shown = q.shown.options[i] ?? option;
          const recommended = q.recommended.includes(option);
          return (
            <label key={option} className={`${row} border-line`}>
              {q.many ? (
                <input
                  type="checkbox"
                  checked={checked.includes(i)}
                  onChange={() => {
                    choose(i);
                  }}
                />
              ) : (
                <input
                  type="radio"
                  name={`ask-${q.id}`}
                  checked={checked.includes(i)}
                  onChange={() => {
                    choose(i);
                  }}
                />
              )}
              <span className="min-w-0 flex-1 wrap-anywhere">{shown}</span>
              {recommended ? (
                <span className="flex-none rounded-full bg-subtle px-1.5 text-label text-muted">
                  {t('ui_answer_recommended')}
                </span>
              ) : null}
            </label>
          );
        })}
        {/* The buttons stay together; Show in page alone goes to the next line where they do not fit */}
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
          <span className="flex items-center gap-2">
            {q.options.length === 0 ? (
              <Button
                kind="primary"
                disabled={answered !== null}
                onClick={() => {
                  press('ok', async () => {
                    if (await onPick([])) settle();
                  });
                }}
              >
                {t('ui_answer_ok')}
              </Button>
            ) : null}
            {q.options.length > 0 ? (
              <Button
                kind="primary"
                disabled={!changed}
                onClick={() => {
                  press(checked.join(','), async () => {
                    if (!(await onPick(checked))) return;
                    setChecks(null);
                    settle();
                  });
                }}
              >
                {t('ui_answer_send')}
              </Button>
            ) : null}
            {answered ? (
              <Button
                onClick={() => {
                  press('clear', async () => {
                    if (await onClear()) settle();
                  });
                }}
              >
                {t('ui_answer_clear')}
              </Button>
            ) : null}
          </span>
          {onShow ? (
            <button type="button" onClick={onShow} className={`ms-auto cursor-pointer text-small text-fg ${LINK_LOOK}`}>
              {t('ui_answer_show')}
            </button>
          ) : null}
        </div>
      </fieldset>
    </section>
  );
}
