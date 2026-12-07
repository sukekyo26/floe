import { CommentIcon } from '@/components/icons';
import { LOOK } from '@/features/answers/components/answer-button';
import { commentsOf, keepOpen, open, type Answers } from '@/features/answers/stores/answers';
import { useStore } from '@/hooks/use-store';
import { t } from '@/lib/t';

interface CommentButtonProps {
  readonly answers: Answers;
  // paneOpen: the pane is drawn, which the press closes while it shows the comments
  readonly paneOpen?: boolean;
  readonly onPress?: () => void;
  // to leads to the page whole, where the pane opens at the comments (a page beside the list), in place of the press
  readonly to?: string;
}

// CommentButton is the bar's button of the comments, of a page whole that takes comments (commentable yes) or would
// (redraw, large), dimmed then: it opens and closes the pane at them, where Add a comment chooses a place. Under 70rem
// it has its mark and count alone; under 40rem the page's menu holds it (BarActions' comment). Beside the list, it
// leads to the page whole
export function CommentButton({ answers, paneOpen = false, onPress, to }: CommentButtonProps) {
  const { page } = useStore(answers.state);
  const chosenTab = useStore(answers.tab);
  const able = page?.commentable;
  if (able !== 'yes' && able !== 'redraw' && able !== 'large') return null;
  const count = commentsOf(page).length;
  const words = count > 0 ? t('ui_comment_count', count) : t('ui_comment_title');
  const look = `${LOOK} narrow:hidden wide:min-w-icon-btn wide:justify-center wide:px-1 ${able === 'yes' ? '' : 'text-muted'}`;
  const inside = (
    <>
      <CommentIcon />
      {/* Under 70rem the bar has the mark and the count alone, the words read out: the page's title keeps its room */}
      <span className="wide:sr-only">{words}</span>
      {count > 0 ? (
        <span aria-hidden="true" className="hidden wide:inline">
          {count}
        </span>
      ) : null}
    </>
  );
  if (to !== undefined)
    return (
      <a
        id="read-comments"
        href={to}
        aria-label={t('ui_comment_whole', count)}
        onClick={(e) => {
          // Followed in this tab, the pane opens there; one opened in another tab is left as kept
          if (e.button === 0 && !e.metaKey && !e.ctrlKey && !e.shiftKey && !e.altKey)
            keepOpen(answers.state.get().slug, 'comments');
        }}
        className={look}
      >
        {inside}
      </a>
    );
  const atComments = paneOpen && (open(page).length === 0 || chosenTab === 'comments');
  return (
    <button
      type="button"
      id="comments-show"
      aria-expanded={atComments}
      // The pane is in the DOM only while open
      aria-controls={atComments ? 'answers' : undefined}
      onClick={onPress}
      className={look}
    >
      {inside}
    </button>
  );
}
