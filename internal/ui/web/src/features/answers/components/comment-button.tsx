import { CommentIcon } from '@/components/icons';
import { LOOK } from '@/features/answers/components/answer-button';
import { commentsOf, open, type Answers } from '@/features/answers/stores/answers';
import { useStore } from '@/hooks/use-store';
import { t } from '@/lib/t';

interface CommentButtonProps {
  readonly answers: Answers;
  // opens tells the press opens or closes the pane at the comments (there are some, or one is begun), not chooses a
  // place; choosing tells the reader is choosing one, shown pressed while the press chooses
  readonly opens: boolean;
  readonly choosing: boolean;
  // paneOpen: the pane is drawn, which the press closes while it shows the comments
  readonly paneOpen: boolean;
  readonly onPress: () => void;
}

// CommentButton is the bar's button of the comments, of a page whole that takes comments (commentable yes) or would
// (redraw, large), dimmed then. Of no comment yet, it chooses a place in the page; once there is one, or one is begun,
// it opens the pane at them, where Add a comment chooses. Under 70rem it has its mark and count alone; under 40rem the
// page's menu holds it (BarActions' comment)
export function CommentButton({ answers, opens, choosing, paneOpen, onPress }: CommentButtonProps) {
  const { page } = useStore(answers.state);
  const chosenTab = useStore(answers.tab);
  const able = page?.commentable;
  if (able !== 'yes' && able !== 'redraw' && able !== 'large') return null;
  const count = commentsOf(page).length;
  const chooses = able === 'yes' && !opens;
  const atComments = paneOpen && (open(page).length === 0 || chosenTab === 'comments');
  return (
    <button
      type="button"
      id="comments-show"
      aria-pressed={chooses ? choosing : undefined}
      aria-expanded={chooses ? undefined : atComments}
      aria-controls={!chooses && atComments ? 'answers' : undefined}
      title={chooses && choosing ? t('ui_comment_choosing') : undefined}
      onClick={onPress}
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
