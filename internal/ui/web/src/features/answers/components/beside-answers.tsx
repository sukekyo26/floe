import { useEffect } from 'react';

import { AnswerStrip } from '@/features/answers/components/answer-strip';
import { beside, open, unanswered, type Answers } from '@/features/answers/stores/answers';
import { useStore } from '@/hooks/use-store';

interface BesideAnswersProps {
  // slug is the page open beside the list, '' for none; href its page whole, where the pane answers it
  readonly slug: string;
  readonly href: string;
  readonly answers?: Answers;
}

// BesideAnswers is the line over a page beside the list that asks something: how many questions, how many unanswered,
// and the way to its page whole. It has no pane: the page is too narrow there
export function BesideAnswers({ slug, href, answers = beside }: BesideAnswersProps) {
  useEffect(() => {
    void answers.load(slug);
  }, [answers, slug]);
  const asks = open(useStore(answers.state).page);
  if (slug === '' || asks.length === 0) return null;
  return (
    <div className="border-b border-line">
      <AnswerStrip id="read-answers" count={asks.length} left={unanswered(asks)} href={href} />
    </div>
  );
}
