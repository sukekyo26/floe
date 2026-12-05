import type { ReactNode } from 'react';

const TONES = {
  plain: 'border-line bg-subtle text-muted',
  good: 'border-good-soft bg-good-soft font-bold text-good-ink',
};

// Badge is a word in a pill: on a row's line under its title (archived, or where a page is on a task), an option
// recommended, or good, a question answered
export function Badge({
  children,
  tone = 'plain',
}: {
  readonly children: ReactNode;
  readonly tone?: keyof typeof TONES;
}) {
  return (
    <span data-testid="badge" className={`truncate rounded-full border px-[0.3rem] text-label ${TONES[tone]}`}>
      {children}
    </span>
  );
}
