import { CommentIcon } from '@/components/icons';
import { LOOK } from '@/features/answers/components/answer-button';
import { usePaneShown } from '@/features/answers/hooks/use-pane-shown';
import { commentsOf, open, type Answers } from '@/features/answers/stores/answers';
import { useStore } from '@/hooks/use-store';
import { t } from '@/lib/t';

interface CommentButtonProps {
  readonly answers: Answers;
  // choosing tells the reader is choosing a place in the page, shown pressed; onPress starts or ends it, or, for a page
  // that takes no comments till it is drawn again, opens the pane at the comments' tab, which tells why
  readonly choosing: boolean;
  // written tells a comment begun and not sent, which the press goes back to rather than choose another place
  readonly written: boolean;
  readonly onPress: () => void;
  // onOpen opens or closes the pane at the comments' tab (the count's button)
  readonly onOpen: () => void;
}

// CommentButton is the bar's buttons of the comments, of a page whole that takes comments (commentable yes) or would
// (redraw, large), dimmed then: Comments, which chooses a place, and beside it, once there is a comment, their count,
// which opens the pane at them. Under 70rem Comments has its mark alone; under 40rem the page's menu holds both
// (BarActions' comment)
export function CommentButton({ answers, choosing, written, onPress, onOpen }: CommentButtonProps) {
  const { page } = useStore(answers.state);
  const chosenTab = useStore(answers.tab);
  const { shown } = usePaneShown(answers);
  const able = page?.commentable;
  if (able !== 'yes' && able !== 'redraw' && able !== 'large') return null;
  const count = commentsOf(page).length;
  const atComments = shown && (open(page).length === 0 || chosenTab === 'comments');
  return (
    <>
      <button
        type="button"
        id="comments-show"
        aria-pressed={able === 'yes' ? choosing : undefined}
        title={choosing ? t('ui_comment_choosing') : written ? t('ui_comment_written') : undefined}
        onClick={onPress}
        className={`${LOOK} narrow:hidden wide:min-w-icon-btn wide:justify-center wide:px-1 ${able === 'yes' ? '' : 'text-muted'}`}
      >
        <CommentIcon />
        {/* Under 70rem the bar has the mark alone, the words read out: the page's title keeps its room */}
        <span className="wide:sr-only">{t('ui_comment_title')}</span>
      </button>
      {count > 0 ? (
        <button
          type="button"
          id="comments-open"
          aria-expanded={atComments}
          aria-controls={atComments ? 'answers' : undefined}
          aria-label={t('ui_comment_see', count)}
          title={t('ui_comment_see', count)}
          onClick={onOpen}
          className={`${LOOK} min-w-icon-btn justify-center px-1 narrow:hidden`}
        >
          {count}
        </button>
      ) : null}
    </>
  );
}
