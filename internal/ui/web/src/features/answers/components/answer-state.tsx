import type { ReactNode } from 'react';

import { AlertIcon, DoneIcon } from '@/components/icons';
import { NoteBox } from '@/components/note-box';

// Mark is the sign of a state beside its name, each of its own shape, not of colour alone: a ring of nothing yet, a
// dot that breathes while waiting for the agent, a tick once it read the answers, a triangle once they changed since
export type Mark = 'none' | 'waiting' | 'read' | 'changed';

const MARKS: Record<Mark, ReactNode> = {
  none: <span className="size-3.5 rounded-full border-2 border-faint" />,
  waiting: (
    <>
      <span className="absolute inset-0 animate-wait rounded-full bg-faint/40" />
      <span className="relative size-2 rounded-full bg-muted" />
    </>
  ),
  read: (
    <span className="grid size-5 place-items-center rounded-full bg-good-soft text-good-ink [&_svg]:size-3.5">
      <DoneIcon />
    </span>
  ),
  changed: (
    <span className="grid place-items-center text-chg [&_svg]:size-4.5">
      <AlertIcon />
    </span>
  ),
};

interface AnswerStateProps {
  readonly mark: Mark;
  readonly name: string;
  // who is whose state it is, quiet before the name and read out with it: the agent's read of the answers
  readonly who?: string;
  // side is at the line's end: a time, or the button to act by
  readonly side?: ReactNode;
  // about is words under the line, of what to do next; box is a warning under it, of what to tell the agent
  readonly about?: string;
  readonly box?: ReactNode;
}

// AnswerState is a state of the answers in one line, its mark, its name in bold and what is at its end, with words
// under it only when there is something to do. A name that leaves no room for the end puts the end on a line of its
// own, at the right, and breaks only when it is wider than the line alone. The name is read out once it changes, not
// as the pane opens
export function AnswerState({ mark, name, who, side, about, box }: AnswerStateProps) {
  return (
    <>
      <div className="flex min-h-icon-btn flex-wrap items-center gap-x-2">
        <span aria-hidden="true" className="relative grid size-5 flex-none place-items-center">
          {MARKS[mark]}
        </span>
        <span aria-live="polite" className="max-w-[calc(100%-1.75rem)] flex-[1_0_auto] text-small text-fg">
          {/* A no-break space keeps who and the name on one line */}
          {who === undefined ? null : <span className="text-muted">{`${who}\u00a0`}</span>}
          <span className="font-bold">{name}</span>
        </span>
        {side === undefined ? null : <span className="ms-auto">{side}</span>}
      </div>
      {about === undefined ? null : <p className="m-0 mt-0.5 ps-7 text-label text-muted">{about}</p>}
      {box === undefined ? null : (
        <NoteBox id="answers-changed" tone="warning" unmarked place="mt-1.5">
          {box}
        </NoteBox>
      )}
    </>
  );
}
