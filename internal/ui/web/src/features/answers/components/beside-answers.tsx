import { useEffect } from 'react';

import { AnswerButton } from '@/features/answers/components/answer-button';
import { CommentButton } from '@/features/answers/components/comment-button';
import { beside, type Answers } from '@/features/answers/stores/answers';

interface BesideAnswersProps {
  // slug is the page open beside the list, '' for none; href its page whole, where the pane answers it
  readonly slug: string;
  readonly href: string;
  readonly answers?: Answers;
}

// BesideAnswers is the bar's buttons of a page beside the list that asks something or takes comments, as the page
// whole's, leading to the page whole: there is no pane beside the list, the page being too narrow there
export function BesideAnswers({ slug, href, answers = beside }: BesideAnswersProps) {
  useEffect(() => {
    void answers.load(slug);
  }, [answers, slug]);
  return (
    <>
      <AnswerButton id="read-answers" answers={answers} to={{ href, label: 'ui_answer_whole' }} />
      <CommentButton answers={answers} to={href} />
    </>
  );
}
