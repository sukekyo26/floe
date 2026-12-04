import type { ReactNode } from 'react';

import { t } from '@/lib/t';

// The class of a field's own box: an input or a select
export const TEXT =
  'h-9 w-full min-w-0 rounded-small border border-line bg-panel px-3 text-body font-normal text-fg shadow-sm placeholder:text-faint';

const HINT = 'font-normal text-faint';

// What the field's control is drawn with: its id, the id of the field's words, and the ids of what is under it
interface Control {
  readonly id: string;
  readonly labelledBy: string;
  readonly describedBy: string | undefined;
}

interface FieldProps {
  // The control's id, or a group's (a list); the ids of the words, the hint, the refusal and the note are made of it
  readonly id: string;
  readonly label: ReactNode;
  readonly optional?: boolean;
  // Words under the control, faint
  readonly hint?: ReactNode;
  // A refusal under the control, said as it comes and hidden while it says nothing
  readonly said?: string;
  // A note under the control, faint, said as it comes
  readonly note?: string;
  // A group of controls is named by its words, which are no label of one control
  readonly group?: boolean;
  readonly hidden?: boolean;
  // place is the field's margins where it stands, nothing of its look
  readonly place?: string;
  readonly children: (control: Control) => ReactNode;
}

// Field is a modal's field: its words over the control, and under it a refusal, a note and a hint, each described by
// the control
export function Field({ id, label, optional, hint, said, note, group, hidden, place, children }: FieldProps) {
  const words = (
    <>
      {label}
      {optional ? (
        <>
          {' '}
          <small className={HINT}>{t('ui_optional')}</small>
        </>
      ) : null}
    </>
  );
  const under = [
    said === undefined ? '' : `${id}-said`,
    note === undefined ? '' : `${id}-note`,
    hint === undefined ? '' : `${id}-hint`,
  ];
  const describedBy = under.filter(Boolean).join(' ') || undefined;
  return (
    <div
      data-testid="field"
      className={`grid gap-1.5 text-small font-semibold${place ? ` ${place}` : ''}`}
      hidden={hidden}
    >
      {group ? (
        <span id={`${id}-head`}>{words}</span>
      ) : (
        <label id={`${id}-head`} htmlFor={id}>
          {words}
        </label>
      )}
      {children({ id, labelledBy: `${id}-head`, describedBy })}
      {said === undefined ? null : (
        <p id={`${id}-said`} aria-live="polite" className="m-0 font-normal text-danger empty:hidden">
          {said}
        </p>
      )}
      {note === undefined ? null : (
        <p id={`${id}-note`} aria-live="polite" className="m-0 font-normal wrap-anywhere text-faint empty:sr-only">
          {note}
        </p>
      )}
      {hint === undefined ? null : (
        <small id={`${id}-hint`} className={HINT}>
          {hint}
        </small>
      )}
    </div>
  );
}
