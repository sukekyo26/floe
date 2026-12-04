import { answered, open, type Answers } from '@/features/answers/stores/answers';
import { useMedia } from '@/hooks/use-media';
import { useStore } from '@/hooks/use-store';
import { ONE_COLUMN } from '@/lib/platform';
import { t } from '@/lib/t';

interface AnswerButtonProps {
  readonly answers: Answers;
  // href leads to the latest version, where the pane answers, while an older one or a diff is shown; onPress opens or
  // closes the pane otherwise
  readonly href?: string | undefined;
  readonly onPress: () => void;
}

const LOOK =
  'me-1 inline-flex h-icon-btn cursor-pointer items-center gap-1.5 rounded-full border border-line bg-panel px-2.5 text-label font-bold whitespace-nowrap text-fg no-underline hover:bg-subtle aria-expanded:border-new aria-expanded:bg-new-soft print:hidden';

// AnswerButton is the bar's button of the pane: how many of the page's questions are answered, a dot while some are
// not. It opens and closes the pane, shown pressed while it is open; for an older version it leads to the latest
export function AnswerButton({ answers, href, onPress }: AnswerButtonProps) {
  const { page } = useStore(answers.state);
  const side = useStore(answers.pane.side());
  const up = useStore(answers.up);
  const narrow = useMedia(ONE_COLUMN);
  const questions = open(page);
  if (questions.length === 0) return null;
  const count = answered(questions);
  const words = (
    <>
      {count < questions.length ? (
        <span data-testid="unanswered" aria-hidden="true" className="size-1.5 rounded-full bg-new" />
      ) : null}
      {t('ui_answer_answered', count, questions.length)}
    </>
  );
  if (href !== undefined)
    return (
      <a id="answers-show" href={href} title={t('ui_answer_latest')} className={LOOK}>
        {words}
      </a>
    );
  return (
    <button
      type="button"
      id="answers-show"
      aria-expanded={narrow ? up : side.open}
      aria-controls="answers"
      onClick={onPress}
      className={LOOK}
    >
      {words}
    </button>
  );
}
