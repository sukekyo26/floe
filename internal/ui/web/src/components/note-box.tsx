import type { ReactNode } from 'react';

import { AlertIcon, InfoIcon } from '@/components/icons';

interface NoteBoxProps {
  readonly id?: string;
  readonly hidden?: boolean;
  readonly testid?: string;
  readonly title?: string;
  // tone is what the box says: a note to read before going on, what changed since, or a mistake
  readonly tone?: 'note' | 'change' | 'mistake';
  // alert reads a mistake out as it comes, the outcome of what was just done
  readonly alert?: boolean;
  // place is the box's margins where it stands, nothing of its look
  readonly place?: string;
  readonly children?: ReactNode;
  // quote is words of another's, under what the box says, kept as written and scrolled past five lines
  readonly quote?: string;
  // action is a button under what the box says, to act on it
  readonly action?: ReactNode;
  // unmarked leaves the mark out, for a narrow place: the words start at the box's edge
  readonly unmarked?: boolean;
}

const TONES = {
  note: { box: 'border-new/40 bg-new-soft [&>svg]:text-new', title: '', Icon: InfoIcon },
  // LIMIT: change takes mistake's mark, or none unmarked: in forced colours, where the colours go, the two look alike,
  // told apart by their words alone (a change says no mistake). Give change a mark of its own if a reader takes one
  // for the other
  change: { box: 'border-chg/40 bg-chg-soft [&>svg]:text-chg', title: 'text-chg', Icon: AlertIcon },
  mistake: { box: 'border-danger/40 bg-danger-soft [&>svg]:text-danger', title: 'text-danger', Icon: AlertIcon },
} as const;

// NoteBox is a note to read before going on, what changed since, or a mistake: its title, if it has one, over what it says, by its mark
export function NoteBox({
  id,
  hidden,
  testid,
  title,
  tone = 'note',
  alert,
  place,
  children,
  quote,
  action,
  unmarked,
}: NoteBoxProps) {
  const look = TONES[tone];
  return (
    <div
      id={id}
      data-testid={testid}
      role={tone === 'mistake' ? (alert ? 'alert' : undefined) : 'note'}
      hidden={hidden}
      className={`flex items-start gap-3 rounded-menu border ${look.box} px-4 py-3 text-small text-fg [&>svg]:mt-0.5 [&>svg]:size-5 [&>svg]:flex-none${place ? ` ${place}` : ''}`}
    >
      {unmarked ? null : <look.Icon />}
      <span className="grid min-w-0 gap-0.5">
        {title ? <b className={`text-body ${look.title}`}>{title}</b> : null}
        {children ? <span className="wrap-anywhere whitespace-pre-wrap">{children}</span> : null}
        {quote ? (
          <span className="mt-1 max-h-[7.5em] overflow-auto border-s-2 border-current/40 ps-2 wrap-anywhere whitespace-pre-wrap">
            {quote}
          </span>
        ) : null}
        {action ? <span className="mt-1.5">{action}</span> : null}
      </span>
    </div>
  );
}
