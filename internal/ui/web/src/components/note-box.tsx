import type { ReactNode } from 'react';

import { AlertIcon, InfoIcon } from '@/components/icons';

interface NoteBoxProps {
  readonly id?: string;
  readonly hidden?: boolean;
  readonly testid?: string;
  readonly title?: string;
  // tone is what the box says: a note to read before going on, or a mistake
  readonly tone?: 'note' | 'mistake';
  // alert reads a mistake out as it comes, the outcome of what was just done
  readonly alert?: boolean;
  // place is the box's margins where it stands, nothing of its look
  readonly place?: string;
  readonly children?: ReactNode;
}

const TONES = {
  note: { box: 'border-new/40 bg-new-soft [&>svg]:text-new', title: '', Icon: InfoIcon },
  mistake: { box: 'border-danger/40 bg-danger-soft [&>svg]:text-danger', title: 'text-danger', Icon: AlertIcon },
} as const;

// NoteBox is a note to read before going on, or a mistake: its title, if it has one, over what it says, by its mark
export function NoteBox({ id, hidden, testid, title, tone = 'note', alert, place, children }: NoteBoxProps) {
  const look = TONES[tone];
  return (
    <div
      id={id}
      data-testid={testid}
      role={tone === 'note' ? 'note' : alert ? 'alert' : undefined}
      hidden={hidden}
      className={`flex items-start gap-3 rounded-menu border ${look.box} px-4 py-3 text-small text-fg [&>svg]:mt-0.5 [&>svg]:size-5 [&>svg]:flex-none${place ? ` ${place}` : ''}`}
    >
      <look.Icon />
      <span className="grid min-w-0 gap-0.5">
        {title ? <b className={`text-body ${look.title}`}>{title}</b> : null}
        {children ? <span className="wrap-anywhere whitespace-pre-wrap">{children}</span> : null}
      </span>
    </div>
  );
}
