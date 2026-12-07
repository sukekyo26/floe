import { Button } from '@/components/button';
import { AnswerState } from '@/features/answers/components/answer-state';
import { TellAgent } from '@/features/answers/components/tell-agent';
import { awaiting, open, type AnswerPage } from '@/features/answers/stores/answers';
import { useMinute } from '@/hooks/use-minute';
import { clock } from '@/lib/time';
import { t } from '@/lib/t';
import { pressOnce } from '@/stores/press-once';

interface AnswerConfirmProps {
  readonly page: AnswerPage;
  readonly slug: string;
  // held: the page has a newer version than the one read, confirmed once it is read again
  readonly held: boolean;
  readonly onConfirm: () => Promise<boolean>;
}

const time = (words: string) => <span className="text-label whitespace-nowrap text-muted">{words}</span>;

// AnswerConfirm is the pane's head over the cards, while a question is left to answer: the state of the answers in one
// line. While agents wait for answers, it says what is left to answer, then gives the button that tells them the
// answers are given, then waits for the agent to read them; while the user tells the agent, it says whether the agent
// read them, and once they changed since, what to tell it
export function AnswerConfirm({ page, slug, held, onConfirm }: AnswerConfirmProps) {
  // Drawn anew every minute, a time of today gets its date once the day changes
  useMinute();
  const questions = open(page);
  if (questions.length === 0) return null;
  const readAt = time(t('ui_answer_state_read_at', clock(page.readAt ?? '')));
  // While the user tells the agent, a question asked back waits for its reply: the words to tell it, in place of any
  const tellQuery =
    page.waitAnswers !== true && awaiting(questions) ? (
      <>
        {t('ui_answer_state_tell')}
        <br />
        <TellAgent id="answers-query-say" slug={slug} query />
      </>
    ) : undefined;
  const state =
    page.read === 'read' && (page.confirmed || page.waitAnswers !== true) ? (
      <AnswerState mark="read" name={t('ui_answer_state_read')} side={time(clock(page.readAt ?? ''))} box={tellQuery} />
    ) : page.waitAnswers !== true ? (
      page.read === 'changed' ? (
        <AnswerState
          mark="changed"
          name={t('ui_answer_state_changed')}
          side={readAt}
          box={
            tellQuery ?? (
              <>
                {t('ui_answer_state_tell')}
                <br />
                <TellAgent id="answers-changed-say" slug={slug} />
              </>
            )
          }
        />
      ) : (
        <AnswerState
          mark="none"
          name={t('ui_answer_state_unread')}
          about={t('ui_wait_answers_tell_about')}
          box={tellQuery}
        />
      )
    ) : page.confirmed ? (
      <AnswerState
        mark="waiting"
        name={t('ui_answer_state_waiting')}
        side={time(t('ui_answer_state_confirmed_at', clock(page.confirmedAt ?? '')))}
      />
    ) : page.answered === true ? (
      <AnswerState
        mark="none"
        name={t('ui_answer_state_ready')}
        about={t('ui_answer_state_ready_about')}
        side={
          <Button
            id="answers-confirm-button"
            kind="primary"
            onClick={() => void pressOnce('answers:confirm', String(page.version), onConfirm)}
          >
            {t('ui_answer_confirm')}
          </Button>
        }
      />
    ) : (
      <AnswerState mark="none" name={t('ui_answer_state_todo')} about={t('ui_answer_state_todo_about')} />
    );
  // As much space over the line as over the pane's title, from the bar's line, and under what is under it: 8px each
  return (
    <fieldset
      id="answers-confirm"
      disabled={held}
      data-confirmed={page.confirmed}
      data-read={page.read ?? ''}
      className="m-0 min-w-0 flex-none border-0 border-b border-line px-4 py-2"
    >
      {state}
    </fieldset>
  );
}
