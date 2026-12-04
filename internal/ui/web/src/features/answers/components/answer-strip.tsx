import { TextLink } from '@/components/text-link';
import { t } from '@/lib/t';

interface AnswerStripProps {
  readonly id: string;
  readonly count: number;
  readonly answered: number;
  // href goes to the page whole, where the pane is (the list's page beside); onOpen opens the pane (the frame's)
  readonly href?: string | undefined;
  readonly onOpen?: (() => void) | undefined;
  readonly controls?: string | undefined;
}

// AnswerStrip is the line of a page's questions to answer and how many are answered: over the page beside the list,
// and under the page whole while the pane is folded or the window narrow. It leads to the pane
export function AnswerStrip({ id, count, answered, href, onOpen, controls }: AnswerStripProps) {
  return (
    <div
      id={id}
      data-count={String(count)}
      data-answered={String(answered)}
      className="flex flex-none items-center gap-3 border-line bg-panel px-4 py-2 text-small print:hidden"
    >
      <span className="min-w-0 flex-1 truncate font-bold text-fg">{t('ui_answer_strip', count, answered)}</span>
      {href ? (
        <TextLink id={`${id}-go`} href={href}>
          {t('ui_answer_strip_go')}
        </TextLink>
      ) : (
        <button
          type="button"
          id={`${id}-open`}
          aria-expanded="false"
          aria-controls={controls}
          onClick={onOpen}
          className="cursor-pointer rounded-small px-1.5 py-0.5 text-new hover:bg-subtle"
        >
          {t('ui_answer_open')} ▲
        </button>
      )}
    </div>
  );
}
