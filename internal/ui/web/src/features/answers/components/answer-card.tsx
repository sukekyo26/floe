import { useRef, useState } from 'react';

import { Badge } from '@/components/badge';
import { Button } from '@/components/button';
import { NoteBox } from '@/components/note-box';
import { CHOICE, Checkbox, Radio } from '@/components/check';
import { AREA } from '@/components/input-block';
import { Said } from '@/components/said';
import type { Question } from '@/features/answers/stores/answers';
import { t } from '@/lib/t';
import { LINK_LOOK } from '@/components/text-link';
import { pressOnce } from '@/stores/press-once';

// TEXT_MAX is ask.TextMax: the most characters an answer's text holds
export const TEXT_MAX = 2000;

interface AnswerCardProps {
  readonly q: Question;
  // held: the page has a newer version than the one read, answered once it is read again
  readonly held: boolean;
  readonly onPick: (picked: number[], text: string) => Promise<boolean>;
  readonly onClear: () => Promise<boolean>;
  // onQuery asks back on the question with the words written, onUnquery takes that away
  readonly onQuery: (text: string) => Promise<boolean>;
  readonly onUnquery: () => Promise<boolean>;
  // onShow brings the question into sight in the page; left out where the page is not beside
  readonly onShow?: (() => void) | undefined;
}

// picked is the indexes of the options an answer picked, of the question as it is (none for one stale). A question of
// OK has one option, OK, picked by an answer with no words
const pickedOf = (q: Question): number[] => {
  if (!q.answer || q.answer.stale) return [];
  if (q.options.length === 0) return q.answer.text === '' ? [0] : [];
  return q.answer.picked.map((p) => q.options.indexOf(p)).filter((i) => i >= 0);
};

// An edit of a card not sent yet, null for each part as sent: the options checked, the words in the box, whether
// Other is chosen, whether Ask back is, and the words in its box
export interface Edit {
  readonly checks: number[] | null;
  readonly words: string | null;
  readonly other: boolean | null;
  readonly asking: boolean | null;
  readonly query: string | null;
}

// Code points, as Go's utf8.RuneCountInString counts them on the server: not graphemes
// oxlint-disable-next-line typescript/no-misused-spread -- code points are what the server counts
export const countOf = (text: string): number => [...text].length;

// draft is what the card holds with edit over the answer or the query sent: the options checked, the words in the box,
// whether Other is chosen, the words sent (trimmed, "" for Other not chosen) and their count, whether they are over the
// most, the same of Ask back and its box, and whether Send sends a change: with Ask back chosen, words other than those
// asked back; else an answer (Other with words, or else an option checked) other than the one sent
export function draft(q: Question, edit: Edit) {
  const sent = pickedOf(q);
  const sentText = q.answer && !q.answer.stale ? q.answer.text : '';
  const checked = edit.checks ?? sent;
  const written = edit.words ?? sentText;
  const chosen = edit.other ?? sentText !== '';
  // LIMIT: trim() and Go's TrimSpace differ on U+0085 and U+FEFF. Words of U+0085 alone, sent as Other, are refused by
  // the server for a question of one option (said as its mistake), and kept as no words, the checks alone, with many
  // and as OK for a question of OK. Mend it if a reader ever writes them
  const text = chosen ? written.trim() : '';
  const count = countOf(text);
  const over = count > TEXT_MAX;
  const some = chosen ? text !== '' : checked.length > 0;
  const sentQuery = q.query?.text ?? '';
  const asking = edit.asking ?? q.query !== undefined;
  const queryWritten = edit.query ?? sentQuery;
  const queryText = queryWritten.trim();
  const queryCount = countOf(queryText);
  const queryOver = queryCount > TEXT_MAX;
  // Other's words not to be sent are dimmed: Other not chosen, or Ask back chosen of one to pick (with many, the group
  // of the answer is dimmed whole, which the box is in)
  const otherDim = written !== '' && (!chosen || (asking && !q.many));
  const changed = asking
    ? !queryOver && queryText !== '' && queryText !== sentQuery
    : !over && some && (text !== sentText || checked.join(',') !== sent.join(','));
  // A question of OK is one of one option, OK, sent as none picked
  const picked = q.options.length === 0 ? [] : checked;
  return {
    checked,
    written,
    chosen,
    text,
    count,
    over,
    changed,
    picked,
    asking,
    queryWritten,
    queryText,
    queryCount,
    queryOver,
    otherDim,
  };
}

// send sends what draft d holds: the words asked back while Ask back is chosen, the answer else
export const send = (
  d: Pick<ReturnType<typeof draft>, 'asking' | 'queryText' | 'picked' | 'text'>,
  on: { pick: (picked: number[], text: string) => Promise<boolean>; query: (text: string) => Promise<boolean> },
): Promise<boolean> => (d.asking ? on.query(d.queryText) : on.pick(d.picked, d.text));

// clear takes away what q has sent: what was asked back on it, or its answer
export const clear = (
  q: Pick<Question, 'query'>,
  on: { clear: () => Promise<boolean>; unquery: () => Promise<boolean> },
): Promise<boolean> => (q.query ? on.unquery() : on.clear());

// AnswerCard is one question in the pane: its options to pick one of or to check, OK alone for a question of none,
// and Other, words in place of them (beside them with many), kept once Send is pressed; then Ask back, words asked of
// the agent in place of an answer, under which its reply shows. Ask back is one more radio after Other, and with many
// one of two radios, Answer over the options checked and Ask back. Send sends the one chosen; the other stays as
// written, dimmed. A pill by the question once answered or asked back, to clear; an answer to the question as it was,
// to answer again. The question's and options' words are text, never HTML. Words written stay in their box when an
// option is picked in place of them, not sent. A press that takes its button away or disables it leaves the focus on
// the card, not on the page's body
export function AnswerCard({ q, held, onPick, onClear, onQuery, onUnquery, onShow }: AnswerCardProps) {
  const answered = q.answer && !q.answer.stale ? q.answer : null;
  const [checks, setChecks] = useState<number[] | null>(null);
  const [words, setWords] = useState<string | null>(null);
  const [other, setOther] = useState<boolean | null>(null);
  const [askingEdit, setAsking] = useState<boolean | null>(null);
  const [query, setQuery] = useState<string | null>(null);
  const d = draft(q, { checks, words, other, asking: askingEdit, query });
  const {
    checked,
    written,
    chosen,
    text,
    count,
    over,
    changed,
    asking,
    queryWritten,
    queryText,
    queryCount,
    queryOver,
    otherDim,
  } = d;
  const box = useRef<HTMLTextAreaElement>(null);
  const queryBox = useRef<HTMLTextAreaElement>(null);
  const card = useRef<HTMLElement>(null);
  const settle = () => {
    setChecks(null);
    setWords(null);
    setOther(null);
    setAsking(null);
    setQuery(null);
    card.current?.focus({ preventScroll: true });
  };
  const shownOptions = q.options.length === 0 ? [t('ui_answer_ok')] : q.shown.options;
  const press = (to: string, act: () => Promise<void>) => {
    void pressOnce(`answer:${q.id}`, to, act);
  };
  const choose = (i: number) => {
    setAsking(false);
    if (!q.many) {
      setChecks([i]);
      setOther(false);
    } else setChecks(checked.includes(i) ? checked.filter((x) => x !== i) : [...checked, i].sort((a, b) => a - b));
  };
  // Typing in the box chooses Other: in place of the option picked, or beside the options checked. Coming into it does
  // not, for the keyboard to pass it on to the buttons
  const choseOther = () => {
    setAsking(false);
    setOther(true);
    if (!q.many) setChecks([]);
  };
  const toBox = () => {
    box.current?.focus();
  };
  // Typing in the box of Ask back chooses it, as Other's box chooses Other
  const askBack = () => {
    setAsking(true);
  };
  const toQueryBox = () => {
    queryBox.current?.focus();
  };
  // A part's id puts _ after the question's id, which holds none, so that question x's x_stale is no other question's
  const part = (name: string) => `answer-${q.id}_${name}`;
  const legend = part('question');
  const stale = q.answer?.stale ? q.answer : null;
  const asked = q.query ?? null;
  const area = (
    <>
      <textarea
        ref={box}
        id={part('text')}
        aria-labelledby={part('other')}
        aria-invalid={over ? true : undefined}
        aria-describedby={part('over')}
        rows={2}
        value={written}
        onChange={(e) => {
          setWords(e.target.value);
          choseOther();
        }}
        className={`${AREA} ${otherDim ? 'opacity-50' : ''}`}
      />
      <Said id={part('over')} said={over ? t('ui_answer_text_over', count, TEXT_MAX) : ''} />
    </>
  );
  const options = shownOptions.map((shown, i) => {
    const recommended = q.options[i] !== undefined && q.recommend === q.options[i];
    return (
      <label key={q.options[i] ?? 'ok'} className={`flex cursor-pointer items-center gap-2 ${CHOICE}`}>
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
            checked={!asking && checked.includes(i)}
            onChange={() => {
              choose(i);
            }}
          />
        )}
        <span className="min-w-0 flex-1 wrap-anywhere">{shown}</span>
        {recommended ? (
          <span className="flex-none">
            <Badge>{t('ui_answer_recommended')}</Badge>
          </span>
        ) : null}
      </label>
    );
  });
  const otherChoice = (
    <div className={`grid gap-1.5 ${CHOICE}`}>
      {/* A press of the pointer that chooses Other goes on to the box; the keys leave the focus on the radio, to
                pass Other by */}
      <label className="flex cursor-pointer items-center gap-2">
        {q.many ? (
          <Checkbox
            checked={chosen}
            onChange={(on) => {
              if (on) choseOther();
              else {
                setAsking(false);
                setOther(false);
              }
            }}
            onPointerChecked={toBox}
          />
        ) : (
          <Radio name={`ask-${q.id}`} checked={!asking && chosen} onChange={choseOther} onPointerChecked={toBox} />
        )}
        <span id={part('other')}>{t('ui_answer_other')}</span>
      </label>
      {area}
    </div>
  );
  return (
    <section
      ref={card}
      id={`answer-${q.id}`}
      data-ask={q.id}
      data-answered={answered ? 'true' : 'false'}
      data-changed={changed ? 'true' : undefined}
      data-stale={stale ? 'true' : undefined}
      data-query={asked ? (asked.reply === '' ? 'waiting' : 'replied') : undefined}
      aria-labelledby={legend}
      aria-describedby={stale ? part('stale') : undefined}
      tabIndex={-1}
      className="scroll-mt-2 rounded-menu border border-line bg-panel p-3 transition-[border-color,box-shadow] duration-300 focus-visible:outline-2 focus-visible:outline-new data-lit:border-new data-lit:ring-2 data-lit:ring-new"
    >
      <fieldset
        disabled={held}
        aria-describedby={stale ? part('stale') : undefined}
        className="m-0 grid min-w-0 gap-2 border-0 p-0"
      >
        {/* The legend holds the pill of the answer, so that whether the question is answered is read with it; the note of
            an answer to the question as it was, a div after it, is read by the describedby of the card and the fieldset */}
        <legend id={legend} className="mb-1 flex w-full flex-wrap items-start gap-x-2 gap-y-1.5 p-0">
          <span className="min-w-[12em] flex-1 text-small font-bold text-fg">
            <span className="me-1 font-mono text-new">Q{q.number}</span>
            {q.shown.question}
          </span>
          {answered ? (
            <span data-done className="flex-none">
              <Badge tone="good">{t('ui_answer_done')}</Badge>
            </span>
          ) : asked ? (
            <span className="flex-none">
              <Badge>{t(asked.reply === '' ? 'ui_answer_query_waiting' : 'ui_answer_query_replied')}</Badge>
            </span>
          ) : null}
        </legend>
        {stale ? (
          <NoteBox id={part('stale')} testid="stale-note" tone="warning" unmarked quote={stale.text}>
            {stale.text === ''
              ? stale.picked.length === 0
                ? t('ui_answer_stale_ok', stale.version)
                : t('ui_answer_stale', stale.version, stale.picked.join(' / '))
              : stale.picked.length === 0
                ? t('ui_answer_stale_text', stale.version)
                : t('ui_answer_stale_both', stale.version, stale.picked.join(' / '))}
          </NoteBox>
        ) : null}
        {q.many ? (
          <>
            <label className={`flex cursor-pointer items-center gap-2 ${CHOICE}`}>
              <Radio
                name={`ask-${q.id}_mode`}
                checked={!asking}
                onChange={() => {
                  setAsking(false);
                }}
              />
              <span id={part('give')}>{t('ui_answer_give')}</span>
            </label>
            {/* The options checked stay while Ask back is chosen, dimmed, not sent; a press on one chooses Answer */}
            <fieldset
              aria-labelledby={part('give')}
              className={`m-0 grid min-w-0 gap-2 border-0 p-0 ps-6 ${asking ? 'opacity-50' : ''}`}
            >
              {options}
              {otherChoice}
            </fieldset>
          </>
        ) : (
          <>
            {options}
            {otherChoice}
          </>
        )}
        <div className={`grid gap-1.5 ${CHOICE}`}>
          <label className="flex cursor-pointer items-center gap-2">
            <Radio
              name={q.many ? `ask-${q.id}_mode` : `ask-${q.id}`}
              checked={asking}
              onChange={askBack}
              onPointerChecked={toQueryBox}
            />
            <span id={part('ask')}>{t('ui_answer_ask_back')}</span>
          </label>
          <textarea
            ref={queryBox}
            id={part('query')}
            aria-labelledby={part('ask')}
            aria-invalid={queryOver ? true : undefined}
            aria-describedby={part('query_over')}
            rows={2}
            value={queryWritten}
            onChange={(e) => {
              setQuery(e.target.value);
              askBack();
            }}
            className={`${AREA} ${!asking && queryWritten !== '' ? 'opacity-50' : ''}`}
          />
          <Said id={part('query_over')} said={queryOver ? t('ui_answer_text_over', queryCount, TEXT_MAX) : ''} />
          {asked && asked.reply !== '' ? (
            <NoteBox id={part('reply')} tone="info" unmarked title={t('ui_answer_reply')} quote={asked.reply} />
          ) : null}
        </div>
        {/* The buttons stay together; Show in page alone goes to the next line where they do not fit */}
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
          <span className="flex items-center gap-2">
            <Button
              kind="primary"
              disabled={!changed}
              onClick={() => {
                press(asking ? `query:${queryText}` : `${checked.join(',')}:${text}`, async () => {
                  if (!(await send(d, { pick: onPick, query: onQuery }))) return;
                  settle();
                });
              }}
            >
              {t('ui_answer_send')}
            </Button>
            {answered || asked ? (
              <Button
                onClick={() => {
                  press('clear', async () => {
                    if (!(await clear(q, { clear: onClear, unquery: onUnquery }))) return;
                    settle();
                  });
                }}
              >
                {t('ui_answer_clear')}
              </Button>
            ) : null}
          </span>
          {onShow ? (
            <button
              type="button"
              data-testid="answer-show"
              onClick={onShow}
              className={`ms-auto cursor-pointer text-small text-fg ${LINK_LOOK}`}
            >
              {t('ui_answer_show')}
            </button>
          ) : null}
        </div>
      </fieldset>
    </section>
  );
}
