import { useRef, type HTMLAttributes, type ReactNode } from 'react';

import { SampleShot, sampleHref } from '@/components/sample-shot';
import { TextLink } from '@/components/text-link';
import { useShrink } from '@/hooks/use-shrink';
import { t } from '@/lib/t';
import type { Samples } from '@/types/kit';

type SampleKind = 'themes' | 'templates' | 'parts';

// samplesKey is what the samples of a kind are drawn of: the drawing read, and for templates and parts the theme of new
// pages; '' before any is read
const samplesKey = (of: SampleKind, samples: Samples | undefined): string =>
  samples ? `${samples.drawing}/${of === 'themes' ? '' : samples.theme}` : '';

interface SampleGridProps extends HTMLAttributes<HTMLElement> {
  readonly as: 'ul' | 'div';
  // of and samples are what the cards' samples are drawn of
  readonly of: SampleKind;
  readonly samples: Samples | undefined;
}

function ShrunkGrid({
  as,
  drawn,
  className = '',
  children,
  ...rest
}: Omit<SampleGridProps, 'of' | 'samples'> & { readonly drawn: string }) {
  const box = useRef<HTMLUListElement & HTMLDivElement>(null);
  // Its cards are those of drawn, the same while it is: watched once, not each time the modal draws
  useShrink(box, drawn);
  const grid = `grid grid-cols-[repeat(auto-fill,minmax(13.5rem,1fr))] gap-3.5 ${className}`;
  return as === 'ul' ? (
    <ul {...rest} ref={box} className={grid}>
      {children}
    </ul>
  ) : (
    <div {...rest} ref={box} className={grid}>
      {children}
    </div>
  );
}

// SampleGrid is a grid of sample cards, the themes' and the help's: 4 across the wide modal, 3 beside the help's
// contents, fewer as it narrows, each sample shrunk to its card. Its cards are kept while what their samples are drawn of
// stays (samplesKey), as a frame drawn anew asks its sample again; it changing, they are all drawn anew
export function SampleGrid({ of, samples, ...rest }: SampleGridProps) {
  const drawn = samplesKey(of, samples);
  return <ShrunkGrid key={drawn} drawn={drawn} {...rest} />;
}

interface SampleCardProps {
  // of and name are the sample drawn and opened larger; of null draws none (a part without an example)
  readonly of: SampleKind | null;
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
