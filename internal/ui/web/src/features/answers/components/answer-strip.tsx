import { TextLink } from '@/components/text-link';
import { t } from '@/lib/t';

interface AnswerStripProps {
  readonly id: string;
  readonly count: number;
  readonly answered: number;
  // href goes to the page whole, where the pane is
  readonly href: string;
}

// AnswerStrip is the line over the page beside the list of its questions to answer and how many are answered, which
// leads to the page whole and its pane
export function AnswerStrip({ id, count, answered, href }: AnswerStripProps) {
  return (
    <div
      id={id}
      data-count={String(count)}
      data-answered={String(answered)}
      className="flex flex-none items-center gap-3 border-line bg-panel px-4 py-2 text-small print:hidden"
    >
      <span className="min-w-0 flex-1 truncate font-bold text-fg">{t('ui_answer_strip', count, answered)}</span>
      <TextLink id={`${id}-go`} href={href}>
        {t('ui_answer_strip_go')}
      </TextLink>
    </div>
  );
}
