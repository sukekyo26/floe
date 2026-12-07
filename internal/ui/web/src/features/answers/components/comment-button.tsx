import { CommentIcon } from '@/components/icons';
import { LOOK } from '@/features/answers/components/answer-button';
import { commentsOf, type Answers } from '@/features/answers/stores/answers';
import { useStore } from '@/hooks/use-store';
import { t } from '@/lib/t';

interface CommentButtonProps {
  readonly answers: Answers;
  // choosing tells the reader is choosing a place in the page, shown pressed; onPress starts or ends it, or, for a page
  // that takes no comments till it is drawn again, opens the pane at the comments' tab, which tells why
  readonly choosing: boolean;
  readonly onPress: () => void;
}

// CommentButton is the bar's button of the comments, of their mark and their count, of a page whole that takes comments
// (commentable yes) or would (redraw, large), dimmed then; of its mark and count alone under 70rem
export function CommentButton({ answers, choosing, onPress }: CommentButtonProps) {
  const { page } = useStore(answers.state);
  const able = page?.commentable;
  if (able !== 'yes' && able !== 'redraw' && able !== 'large') return null;
  const count = commentsOf(page).length;
  return (
    <button
      type="button"
      id="comments-show"
      aria-pressed={able === 'yes' ? choosing : undefined}
      title={choosing ? t('ui_comment_choosing') : undefined}
      onClick={onPress}
      // Under 40rem the page's menu holds it (BarActions' comment)
      className={`${LOOK} narrow:hidden wide:min-w-icon-btn wide:justify-center wide:px-1 ${able === 'yes' ? '' : 'text-muted'}`}
    >
      <CommentIcon />
      {/* Under 70rem the bar has the mark and the count alone, the words read out: the page's title keeps its room */}
      <span className="wide:sr-only">{count > 0 ? t('ui_comment_count', count) : t('ui_comment_title')}</span>
      {count > 0 ? (
        <span aria-hidden="true" className="hidden wide:inline">
          {count}
        </span>
      ) : null}
    </button>
  );
}
