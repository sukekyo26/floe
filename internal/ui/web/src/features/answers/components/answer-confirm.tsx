import { Badge } from '@/components/badge';
import { Button } from '@/components/button';
import { open, type AnswerPage } from '@/features/answers/stores/answers';
import { t } from '@/lib/t';
import { pressOnce } from '@/stores/press-once';

interface AnswerConfirmProps {
  readonly page: AnswerPage;
  // held: the page has a newer version than the one read, confirmed once it is read again
  readonly held: boolean;
  readonly onConfirm: () => Promise<boolean>;
}

// AnswerConfirm is the pane's head over the cards, while a question is left to answer: where the answers go, in words
// of one line for each state, and, while agents wait for answers, the button that tells them the answers are given
// once every question is answered, as the server tells it, Confirmed after it is pressed, till an answer changes,
// with whether the agent read them
export function AnswerConfirm({ page, held, onConfirm }: AnswerConfirmProps) {
  const questions = open(page);
  if (questions.length === 0) return null;
  const can = page.waitAnswers === true && !page.confirmed && page.answered === true;
  const words = !page.waitAnswers
    ? 'ui_answer_kept'
    : page.confirmed
      ? page.read
        ? 'ui_answer_confirmed_read'
        : 'ui_answer_confirmed_waiting'
      : can
        ? 'ui_answer_confirm_about'
        : 'ui_answer_confirm_none';
  // As much space under its words as over the pane's title, from the bar's line: 8px each
  return (
    <fieldset
      id="answers-confirm"
      disabled={held}
      data-confirmed={page.confirmed}
      data-read={page.read === true}
      className="m-0 flex min-w-0 flex-none items-center gap-3 border-0 border-b border-line px-4 py-2"
    >
      <p className="m-0 min-w-0 flex-1 text-label text-muted">{t(words)}</p>
      {page.confirmed ? <Badge tone="good">{t('ui_answer_confirmed')}</Badge> : null}
      {can ? (
        <Button
          id="answers-confirm-button"
          kind="primary"
          onClick={() => void pressOnce('answers:confirm', String(page.version), onConfirm)}
        >
          {t('ui_answer_confirm')}
        </Button>
      ) : null}
    </fieldset>
  );
}
