import { Badge } from '@/components/badge';
import { Button } from '@/components/button';
import { answered, open, type AnswerPage } from '@/features/answers/stores/answers';
import { t } from '@/lib/t';
import { pressOnce } from '@/stores/press-once';

interface AnswerConfirmProps {
  readonly page: AnswerPage;
  // held: the page has a newer version than the one read, confirmed once it is read again
  readonly held: boolean;
  readonly onConfirm: () => Promise<boolean>;
}

const WORDS = 'm-0 text-label text-muted';

// AnswerConfirm is the pane's foot that tells the agent the answers are given, while agents wait for answers and a
// question is left to answer: none before an answer, the button once one is, and Confirmed after it is pressed, till an
// answer changes
export function AnswerConfirm({ page, held, onConfirm }: AnswerConfirmProps) {
  const questions = open(page);
  if (!page.waitAnswers || questions.length === 0) return null;
  const count = answered(questions);
  return (
    <fieldset
      id="answers-confirm"
      disabled={held}
      data-confirmed={page.confirmed}
      className="m-0 grid min-w-0 gap-1.5 border-0 border-t border-line p-0 pt-3"
    >
      {page.confirmed ? (
        <>
          <div className="flex">
            <Badge tone="good">{t('ui_answer_confirmed')}</Badge>
          </div>
          <p className={WORDS}>{t('ui_answer_confirmed_about')}</p>
        </>
      ) : count === 0 ? (
        <p className={WORDS}>{t('ui_answer_confirm_none')}</p>
      ) : (
        <>
          <div className="flex items-center justify-between gap-2">
            <span className="text-small text-fg">{t('ui_answer_confirm_count', count, questions.length)}</span>
            <Button
              id="answers-confirm-button"
              kind="primary"
              onClick={() => void pressOnce('answers:confirm', String(page.version), onConfirm)}
            >
              {t('ui_answer_confirm')}
            </Button>
          </div>
          <p className={WORDS}>{t('ui_answer_confirm_about')}</p>
        </>
      )}
    </fieldset>
  );
}
