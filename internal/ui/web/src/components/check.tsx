// The box of a check box or a radio: the frame darkens with the label under the pointer, and checked it is ink. Forced
// colors drop the drawn mark (a ground and a gradient), so there the browser draws its own box. A class written right
// before ${…} is not read by Tailwind (no CSS is made for it): keep a space between them
import type { MouseEvent } from 'react';

const BOX =
  'm-0 size-4 flex-none cursor-pointer appearance-none border-[1.5px] border-box-line bg-panel transition-colors duration-120 enabled:hover:border-ink [@media(hover:hover)]:enabled:in-[label:hover]:border-ink disabled:cursor-[inherit] disabled:opacity-50 checked:border-ink forced-colors:appearance-auto';

// The frame of a row that holds a check box or a radio and its words, new-coloured while its box is checked; its
// layout is the user's (a line, or a grid with more under it)
export const CHOICE =
  'rounded-small border border-line px-2.5 py-1.5 text-small has-checked:border-new has-checked:bg-new-soft has-disabled:cursor-progress';

interface CheckboxProps {
  readonly checked: boolean;
  readonly onChange: (checked: boolean) => void;
  readonly id?: string;
  readonly testid?: string;
  // label names the box where no label element holds it
  readonly label?: string;
  // place is the box's margins where it stands, nothing of its look
  readonly place?: string;
  readonly onPointerChecked?: () => void;
}

// pointerChecked calls then on a press of the pointer, on the box or its label, that leaves the box checked: not on
// the keys' (arrows and Space click with a detail of 0)
// LIMIT: the detail of a press on the label is checked in Chrome alone; where another browser or a screen reader gives
// 0, the focus stays on the box, nothing lost. Look again if a reader says the box does not take the focus
const pointerChecked = (then: (() => void) | undefined) => (e: MouseEvent<HTMLInputElement>) => {
  if (then && e.detail > 0 && e.currentTarget.checked) then();
};

// Checkbox is a check box of the management page, its words in the label around it: a tick on ink once checked
export function Checkbox({ checked, onChange, id, testid, label, place, onPointerChecked }: CheckboxProps) {
  return (
    <input
      type="checkbox"
      id={id}
      data-testid={testid}
      aria-label={label}
      checked={checked}
      onChange={(e) => {
        onChange(e.currentTarget.checked);
      }}
      onClick={pointerChecked(onPointerChecked)}
      className={`${BOX} rounded-small checked:bg-ink checked:[background-image:var(--tick)] checked:[background-size:12px] checked:[background-position:center] checked:[background-repeat:no-repeat] ${place ?? ''}`}
    />
  );
}

interface RadioProps {
  readonly checked: boolean;
  readonly onChange: () => void;
  readonly name: string;
  readonly value?: string;
  readonly place?: string;
  readonly onPointerChecked?: () => void;
}

// Radio is a radio of the management page, its words in the label around it: an ink dot in an ink ring once checked
export function Radio({ checked, onChange, name, value, place, onPointerChecked }: RadioProps) {
  return (
    <input
      type="radio"
      name={name}
      value={value}
      checked={checked}
      onChange={onChange}
      onClick={pointerChecked(onPointerChecked)}
      className={`${BOX} rounded-full checked:[background-image:radial-gradient(circle,var(--color-ink)_0_3.5px,transparent_4px)] ${place ?? ''}`}
    />
  );
}
