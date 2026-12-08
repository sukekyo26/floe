import { useEffect, useRef, useState, type ReactNode } from 'react';

import { Badge } from '@/components/badge';
import { Button } from '@/components/button';
import { AREA } from '@/components/input-block';
import { NoteBox } from '@/components/note-box';
import { Said } from '@/components/said';
import { LINK_LOOK } from '@/components/text-link';
import { countOf, TEXT_MAX } from '@/features/answers/components/answer-card';
import type { Comment, Place } from '@/features/answers/stores/answers';
import { t } from '@/lib/t';
import { clock } from '@/lib/time';
import { pressOnce } from '@/stores/press-once';
import { messageOf } from '@/utils/errors';

const CARD =
  'scroll-my-3 rounded-menu border border-line bg-panel p-3 transition-[border-color,box-shadow] duration-300 focus-visible:outline-2 focus-visible:outline-new data-lit:border-new data-lit:ring-2 data-lit:ring-new';

// ShowLink is a card's button that brings its place into sight in the page, as an answer card's
function ShowLink({ onShow }: { readonly onShow: () => void }) {
  return (
    <button
      type="button"
      data-testid="comment-show"
      onClick={onShow}
      className={`ms-auto cursor-pointer text-small text-fg ${LINK_LOOK}`}
    >
      {t('ui_answer_show')}
    </button>
  );
}

// Head is the place's name over a card: the server's head of it as it is, '' while it is read
function Head({ id, children }: { readonly id: string; readonly children: ReactNode }) {
  return (
    <h3 id={id} className="m-0 text-small font-bold wrap-anywhere text-fg">
      {children}
    </h3>
  );
}

interface NewCommentProps {
  readonly pointer: string;
  // place reads the head of the place, null for one the latest version has not
  readonly place: (pointer: string) => Promise<Place | null>;
  // held: the page has a newer version than the one read, written on once it is read again
  readonly held: boolean;
  readonly onSend: (text: string) => Promise<boolean>;
  readonly onCancel: () => void;
  readonly onShow: () => void;
  // onWritten is told whether words are written in it, false as it goes
  readonly onWritten: (written: boolean) => void;
}

// NewComment is the card of a place chosen in the page, not commented on yet: its head, read from the server, the box
// to write in, Send and Cancel. Its words stay while a newer version is read again, as it is kept by its place
// inSight scrolls the pane the least that shows the whole card with the gap of the cards around it (its scroll margin),
// its top first where it is taller than the pane: not at all where the card is in sight
export function inSight(card: HTMLElement): void {
  const box = card.closest<HTMLElement>('#answers-panel');
  if (!box) return;
  const r = card.getBoundingClientRect();
  const b = box.getBoundingClientRect();
  if (r.top >= b.top && r.bottom <= b.bottom) return;
  card.scrollIntoView({ block: card.offsetHeight > box.clientHeight ? 'start' : 'nearest' });
}

export function NewComment({ pointer, place, held, onSend, onCancel, onShow, onWritten }: NewCommentProps) {
  const [head, setHead] = useState<Place | null | undefined>(undefined);
  const [failed, setFailed] = useState('');
  // The place's head read grows the card, which comes in sight again while written in
  const self = useRef<HTMLElement>(null);
  useEffect(() => {
    if (self.current?.contains(document.activeElement)) inSight(self.current);
  }, [head, failed]);
  const [words, setWords] = useState('');
  useEffect(() => {
    let live = true;
    place(pointer).then(
      (got) => {
        if (live) setHead(got);
      },
      (err: unknown) => {
        if (live) setFailed(t('ui_comment_place_failed', messageOf(err)));
      },
    );
    return () => {
      live = false;
    };
  }, [place, pointer]);
  const text = words.trim();
  const written = text !== '';
  useEffect(() => {
    onWritten(written);
  }, [onWritten, written]);
  useEffect(
    () => () => {
      onWritten(false);
    },
    [onWritten],
  );
  const count = countOf(text);
  const over = count > TEXT_MAX;
  const gone = head === null;
  return (
    <section
      ref={self}
      id="comment-new"
      data-comment-new={pointer}
      aria-labelledby="comment-new_head"
      tabIndex={-1}
      className={`${CARD} border-new`}
    >
      <fieldset disabled={held} className="m-0 grid min-w-0 gap-2 border-0 p-0">
        <Head id="comment-new_head">{head ? head.head : ''}</Head>
        {gone ? (
          <NoteBox id="comment-new_gone" tone="warning" unmarked>
            {t('ui_comment_gone')}
          </NoteBox>
        ) : null}
        {failed === '' ? null : (
          <NoteBox tone="error" unmarked>
            {failed}
          </NoteBox>
        )}
        <textarea
          id="comment-new_text"
          aria-label={t('ui_comment_write')}
          aria-invalid={over ? true : undefined}
          aria-describedby="comment-new_over"
          rows={3}
          value={words}
          disabled={gone}
          onChange={(e) => {
            setWords(e.target.value);
          }}
          className={AREA}
        />
        <Said id="comment-new_over" said={over ? t('ui_answer_text_over', count, TEXT_MAX) : ''} />
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
          <span className="flex items-center gap-2">
            <Button
              id="comment-new_send"
              kind="primary"
              disabled={gone || over || text === ''}
              onClick={() => {
                void pressOnce(`comment:${pointer}`, text, () => onSend(text));
              }}
            >
              {t('ui_answer_send')}
            </Button>
            <Button id="comment-new_cancel" onClick={onCancel}>
              {t('ui_cancel')}
            </Button>
          </span>
          {gone ? null : <ShowLink onShow={onShow} />}
        </div>
      </fieldset>
    </section>
  );
}

interface CommentCardProps {
  readonly c: Comment;
  readonly held: boolean;
  readonly onDelete: () => Promise<boolean>;
  readonly onShow: () => void;
}

// CommentCard is a comment sent: its place's head, the words, the version and time it was written on, whether it
// waits for the agent's reply, the reply, and whether its place changed since or is gone from the latest version
export function CommentCard({ c, held, onDelete, onShow }: CommentCardProps) {
  const part = (name: string) => `comment-${c.id}_${name}`;
  return (
    <section
      id={`comment-${c.id}`}
      data-comment={c.id}
      data-reply={c.reply === '' ? 'waiting' : 'replied'}
      data-stale={c.stale ? 'true' : undefined}
      data-lost={c.lost ? 'true' : undefined}
      aria-labelledby={part('head')}
      tabIndex={-1}
      className={CARD}
    >
      <fieldset disabled={held} className="m-0 grid min-w-0 gap-2 border-0 p-0">
        <div className="flex flex-wrap items-start gap-x-2 gap-y-1.5">
          <span className="min-w-[12em] flex-1">
            <Head id={part('head')}>{c.head}</Head>
          </span>
          <span className="flex-none">
            <Badge>{t(c.reply === '' ? 'ui_answer_query_waiting' : 'ui_answer_query_replied')}</Badge>
          </span>
        </div>
        <p className="m-0 text-small wrap-anywhere whitespace-pre-wrap text-fg">{c.text}</p>
        <p className="m-0 text-label text-muted">{clock(c.at)}</p>
        {c.lost || c.stale ? (
          <NoteBox id={part('note')} tone="warning" unmarked>
            {t(c.lost ? 'ui_comment_lost' : 'ui_comment_stale')}
          </NoteBox>
        ) : null}
        {c.reply === '' ? null : (
          <NoteBox id={part('reply')} tone="info" unmarked title={t('ui_answer_reply')} quote={c.reply} />
        )}
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
          <Button
            onClick={() => {
              void pressOnce(`comment:${c.id}`, 'delete', onDelete);
            }}
          >
            {t('ui_delete')}
          </Button>
          {c.lost ? null : <ShowLink onShow={onShow} />}
        </div>
      </fieldset>
    </section>
  );
}
