import { useRef, useState } from 'react';

import { Button } from '@/components/button';
import { Checkbox, Radio } from '@/components/check';
import { AREA } from '@/components/input-block';
import type { Question } from '@/features/answers/stores/answers';
import { t } from '@/lib/t';
import { LINK_LOOK } from '@/components/text-link';
import { pressOnce } from '@/stores/press-once';

// TEXT_MAX is ask.TextMax: the most characters an answer's text holds
const TEXT_MAX = 2000;

interface AnswerCardProps {
  readonly q: Question;
  // held: the page has a newer version than the one read, answered once it is read again
  readonly held: boolean;
  readonly onPick: (picked: number[], text: string) => Promise<boolean>;
  readonly onClear: () => Promise<boolean>;
  // onShow brings the question into sight in the page; left out where the page is not beside
  readonly onShow?: (() => void) | undefined;
}

// picked is the indexes of the options an answer picked, of the question as it is (none for one stale)
const pickedOf = (q: Question): number[] =>
  q.answer && !q.answer.stale ? q.answer.picked.map((p) => q.options.indexOf(p)).filter((i) => i >= 0) : [];

// AnswerCard is one question in the pane: its options to pick one of or to check, and Other, words in place of them
// (beside them with many), kept once its button is pressed; or OK, or words in place of OK; a pill by the question
// once answered, to clear; an answer to the question as it was, to answer again. The question's and options' words
// are text, never HTML. Words written stay in their box when an option is picked in place of them, not sent. A press
// that takes its button away or disables it leaves the focus on the card, not on the page's body
export function AnswerCard({ q, held, onPick, onClear, onShow }: AnswerCardProps) {
  const sent = pickedOf(q);
  const answered = q.answer && !q.answer.stale ? q.answer : null;
  const sentText = answered?.text ?? '';
  const [checks, setChecks] = useState<number[] | null>(null);
  const [words, setWords] = useState<string | null>(null);
  const [other, setOther] = useState<boolean | null>(null);
  const box = useRef<HTMLTextAreaElement>(null);
  const card = useRef<HTMLElement>(null);
  const settle = () => {
    card.current?.focus({ preventScroll: true });
  };
  const checked = checks ?? sent;
  const written = words ?? sentText;
  const ok = q.options.length === 0;
  // Other is chosen: words in place of the options, or beside them with many; always so for OK
  const chosen = ok || (other ?? sentText !== '');
  // LIMIT: trim() and Go's TrimSpace differ on U+0085 and U+FEFF: words of U+0085 alone are refused by the server, said
  // as its mistake. Mend it if a reader ever writes them
  const text = chosen ? written.trim() : '';
  // Code points, as Go's utf8.RuneCountInString counts them on the server: not graphemes
  // oxlint-disable-next-line typescript/no-misused-spread -- code points are what the server counts
  const count = [...text].length;
  const over = count > TEXT_MAX;
  const press = (to: string, act: () => Promise<void>) => {
    void pressOnce(`answer:${q.id}`, to, act);
  };
  const choose = (i: number) => {
    if (!q.many) {
      setChecks([i]);
      setOther(false);
    } else setChecks(checked.includes(i) ? checked.filter((x) => x !== i) : [...checked, i].sort((a, b) => a - b));
  };
  // Typing in the box chooses Other: in place of the option picked, or beside the options checked. Coming into it does
  // not, for the keyboard to pass it on to the buttons
  const choseOther = () => {
    if (ok) return;
    setOther(true);
    if (!q.many) setChecks([]);
  };
  const toBox = () => {
    box.current?.focus();
  };
  const legend = `ask-${q.id}-q`;
  // What is picked or written and not sent yet: the button saves it, and the answer kept stays till then. OK is
  // pressed on a question of OK not answered, nothing changed
  const some = ok || (chosen ? text !== '' : checked.length > 0);
  const edited = text !== sentText || (!ok && checked.join(',') !== sent.join(','));
  const changed = !over && some && edited;
  const pressable = ok ? !over && (!answered || edited) : changed;
  const row =
    'flex cursor-pointer items-center gap-2 rounded-small border px-2.5 py-1.5 text-small has-checked:border-new has-checked:bg-new-soft has-disabled:cursor-progress';
  const stale = q.answer?.stale ? q.answer : null;
  const area = (
    <>
      <textarea
        ref={box}
        id={`answer-${q.id}-text`}
        aria-labelledby={`answer-${q.id}-other`}
        aria-invalid={over ? true : undefined}
        aria-describedby={over ? `answer-${q.id}-over` : undefined}
        rows={2}
        value={written}
        onChange={(e) => {
          setWords(e.target.value);
          choseOther();
        }}
        className={`${AREA} text-small ${!chosen && written !== '' ? 'opacity-50' : ''}`}
      />
      {over ? (
        <span id={`answer-${q.id}-over`} className="text-label text-danger">
          {t('ui_answer_text_over', count, TEXT_MAX)}
        </span>
      ) : null}
    </>
  );
  return (
    <section
      ref={card}
      id={`answer-${q.id}`}
      data-ask={q.id}
      data-answered={answered ? 'true' : 'false'}
      data-changed={changed ? 'true' : undefined}
      data-stale={stale ? 'true' : undefined}
      aria-labelledby={legend}
      tabIndex={-1}
      className="scroll-mt-2 rounded-menu border border-line bg-panel p-3 transition-[border-color,box-shadow] duration-300 focus-visible:outline-2 focus-visible:outline-new data-lit:border-new data-lit:ring-2 data-lit:ring-new"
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
          {stale ? (
            <span
              data-stale-note
              className="grid w-full gap-1 rounded-small bg-chg-soft px-2.5 py-1.5 text-small text-chg"
            >
              <span>
                {stale.text === ''
                  ? stale.picked.length === 0
                    ? t('ui_answer_stale_ok', stale.version)
                    : t('ui_answer_stale', stale.version, stale.picked.join(' / '))
                  : stale.picked.length === 0
                    ? t('ui_answer_stale_text', stale.version)
                    : t('ui_answer_stale_both', stale.version, stale.picked.join(' / '))}
              </span>
              {stale.text === '' ? null : (
                <span className="max-h-[7.5em] overflow-auto border-s-2 border-chg ps-2 wrap-anywhere whitespace-pre-wrap">
                  {stale.text}
                </span>
              )}
            </span>
          ) : null}
        </legend>
        {q.options.map((option, i) => {
          const shown = q.shown.options[i] ?? option;
          const recommended = q.recommended.includes(option);
          return (
            <label key={option} className={`${row} border-line`}>
              {q.many ? (
                <Checkbox
                  checked={checked.includes(i)}
                  onChange={() => {
                    choose(i);
                  }}
                />
              ) : (
                <Radio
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
        {ok ? (
          <div className="grid gap-1">
            <span id={`answer-${q.id}-other`} className="text-label text-muted">
              {t('ui_answer_other_ok')} <small className="text-faint">{t('ui_optional')}</small>
            </span>
            {area}
          </div>
        ) : (
          <div className="grid gap-1.5 rounded-small border border-line px-2.5 py-1.5 text-small has-checked:border-new has-checked:bg-new-soft">
            {/* A press of the pointer that chooses Other goes on to the box; the keys leave the focus on the radio, to
                pass Other by */}
            <label className="flex cursor-pointer items-center gap-2">
              {q.many ? (
                <Checkbox
                  checked={chosen}
                  onChange={(on) => {
                    if (on) choseOther();
                    else setOther(false);
                  }}
                  onPointerChecked={toBox}
                />
              ) : (
                <Radio name={`ask-${q.id}`} checked={chosen} onChange={choseOther} onPointerChecked={toBox} />
              )}
              <span id={`answer-${q.id}-other`}>{t('ui_answer_other')}</span>
            </label>
            {area}
          </div>
        )}
        {/* The buttons stay together; Show in page alone goes to the next line where they do not fit */}
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
          <span className="flex items-center gap-2">
            <Button
              kind="primary"
              disabled={!pressable}
              onClick={() => {
                press(`${checked.join(',')}:${text}`, async () => {
                  if (!(await onPick(ok ? [] : checked, text))) return;
                  setChecks(null);
                  setWords(null);
                  setOther(null);
                  settle();
                });
              }}
            >
              {ok && text === '' ? t('ui_answer_ok') : t('ui_answer_send')}
            </Button>
            {answered ? (
              <Button
                onClick={() => {
                  press('clear', async () => {
                    if (!(await onClear())) return;
                    setChecks(null);
                    setWords(null);
                    setOther(null);
                    settle();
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
