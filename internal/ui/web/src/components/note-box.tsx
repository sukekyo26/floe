import type { ReactNode } from 'react';

import { InfoIcon } from '@/components/icons';

interface NoteBoxProps {
  readonly id?: string;
  readonly hidden?: boolean;
  readonly testid?: string;
  readonly title: string;
  readonly children: ReactNode;
}

// NoteBox is a note to read before going on, not a mistake: its title over what it says, by an info mark
export function NoteBox({ id, hidden, testid, title, children }: NoteBoxProps) {
  return (
    <div
      id={id}
      data-testid={testid}
      role="note"
      hidden={hidden}
      className="flex items-start gap-3 rounded-menu border border-new/40 bg-new-soft px-4 py-3 text-small text-fg [&>svg]:mt-0.5 [&>svg]:size-5 [&>svg]:flex-none [&>svg]:text-new"
    >
      <InfoIcon />
      <span className="grid gap-0.5">
        <b className="text-body">{title}</b>
        <span>{children}</span>
      </span>
    </div>
  );
}
