import type { ReactNode } from 'react';

import { SampleShot, sampleHref } from '@/components/sample-shot';
import { TextLink } from '@/components/text-link';
import { t } from '@/lib/t';

// SAMPLE_GRID is the grid of sample cards, the themes' and the help's: 4 across the wide modal, 3 beside the help's
// contents, fewer as it narrows
export const SAMPLE_GRID = 'grid grid-cols-[repeat(auto-fill,minmax(13.5rem,1fr))] gap-3.5';

interface SampleCardProps {
  // of and name are the sample drawn and opened larger; of null draws none (a part without an example)
  readonly of: 'themes' | 'templates' | 'parts' | null;
  readonly name: string;
  // title is the name row, before the link to the sample larger
  readonly title: ReactNode;
  // body is what the card says under its name
  readonly body?: ReactNode;
  // pick is a radio the card chooses: the card but its link is then the radio's label
  readonly pick?: ReactNode;
  readonly className?: string;
  readonly testid?: string;
}

// SampleCard is a card of a sample: the sample, its name with a link to it larger, and what it is. The link stands
// beside the name's first line but outside the label, so that it opens the sample and picks nothing; the label's
// ::after covers the whole card, its edge too, the link over it. A card without a sample has no row for it
export function SampleCard({ of, name, title, body, pick, className = '', testid }: SampleCardProps) {
  const inner = (
    <>
      {pick}
      {of ? (
        <span className="col-span-2 grid">
          <SampleShot src={sampleHref(of, name)} title={name} />
        </span>
      ) : null}
      <span
        className={`${of ? 'col-start-1' : 'col-span-2'} flex min-w-0 flex-wrap items-center gap-1.5 self-baseline`}
      >
        {title}
      </span>
      <span className="col-span-2 grid content-start gap-1">{body}</span>
    </>
  );
  const grid = `col-span-2 ${of ? 'row-span-3' : 'row-span-2'} col-start-1 row-start-1 grid grid-cols-subgrid grid-rows-subgrid`;
  return (
    <div
      data-testid={testid}
      className={`relative grid grid-cols-[minmax(0,1fr)_auto] ${of ? 'grid-rows-[auto_auto_1fr]' : 'grid-rows-[auto_1fr]'} gap-x-2 gap-y-1.5 rounded-menu border border-line bg-frame-bg px-2.25 pt-2.25 pb-2.75 ${className}`}
    >
      {pick ? (
        <label className={`${grid} cursor-pointer after:absolute after:inset-0 after:content-['']`}>{inner}</label>
      ) : (
        <div className={grid}>{inner}</div>
      )}
      {of ? (
        <span className="relative col-start-2 row-start-2 self-baseline text-label">
          <TextLink
            href={sampleHref(of, name)}
            target="_blank"
            rel="noopener"
            aria-label={t('ui_help_larger_of', name)}
            data-testid="sample-larger"
          >
            {t('ui_help_larger')} ↗
          </TextLink>
        </span>
      ) : null}
    </div>
  );
}
