import { AnswerIcon } from '@/components/icons';
import { answered, keepOpen, open, type Answers } from '@/features/answers/stores/answers';
import { usePaneShown } from '@/features/answers/hooks/use-pane-shown';
import { useStore } from '@/hooks/use-store';
import { t } from '@/lib/t';

interface AnswerButtonProps {
  readonly answers: Answers;
  readonly id?: string;
  // to leads to where the pane answers, the latest version (from an older one or a diff) or the page whole (from beside
  // the list), named by its label with the counts; onPress opens or closes the pane otherwise
  readonly to?: { href: string; label: 'ui_answer_latest' | 'ui_answer_whole' } | undefined;
  readonly onPress?: () => void;
}

// LOOK is the look of the bar's buttons of the pane, CommentButton's too
export const LOOK =
  'me-1 inline-flex h-icon-btn cursor-pointer items-center gap-1.5 rounded-full border border-line bg-panel px-2.5 text-label font-bold whitespace-nowrap text-fg no-underline [&_svg]:size-4 hover:bg-subtle aria-expanded:border-new aria-expanded:bg-new-soft aria-pressed:border-new aria-pressed:bg-new-soft print:hidden';

// AnswerButton is the bar's button of the pane, of the answers' mark: how many of the page's questions are answered,
// named with the word answered. It opens and closes the pane, shown pressed while it is open, or leads to where the pane answers
export function AnswerButton({ answers, id = 'answers-show', to, onPress }: AnswerButtonProps) {
  const { page } = useStore(answers.state);
  const { shown } = usePaneShown(answers);
  const tab = useStore(answers.tab);
  const questions = open(page);
  if (questions.length === 0) return null;
  const count = answered(questions);
  const words = (
    <>
      <AnswerIcon />
      {t('ui_answer_answered', count, questions.length)}
    </>
  );
  if (to)
    return (
      <a
        id={id}
        href={to.href}
        aria-label={t(to.label, count, questions.length)}
        onClick={(e) => {
          // Followed in this tab, the pane opens there; one opened in another tab is left as kept
          if (e.button === 0 && !e.metaKey && !e.ctrlKey && !e.shiftKey && !e.altKey)
            keepOpen(answers.state.get().slug, 'answers');
        }}
        className={LOOK}
      >
        {words}
      </a>
    );
  return (
    <button
      type="button"
      id={id}
      // Open at the comments' tab, the pane is the comments' button's
      aria-expanded={shown && tab === 'answers'}
      // The pane is in the DOM only while open
      aria-controls={shown ? 'answers' : undefined}
      aria-label={t('ui_answer_count', count, questions.length)}
      onClick={onPress}
      className={LOOK}
    >
      {words}
    </button>
  );
}
