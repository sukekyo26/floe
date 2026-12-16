import { Button } from '@/components/button';
import { AnswerState, type AnswerStateProps } from '@/features/answers/components/answer-state';
import { TellAgent } from '@/features/answers/components/tell-agent';
import { standing, type AnswerPage, type Standing } from '@/features/answers/stores/answers';
import { useMinute } from '@/hooks/use-minute';
import { clock } from '@/lib/time';
import { t } from '@/lib/t';
import { pressOnce } from '@/stores/press-once';
import type { MessageKey } from '@/types/messages.gen';

interface AnswerConfirmProps {
  readonly page: AnswerPage;
  readonly slug: string;
  // held: the page has a newer version than the one read, confirmed once it is read again
  readonly held: boolean;
  readonly onConfirm: () => Promise<boolean>;
}

const time = (words: string) => <span className="text-label whitespace-nowrap text-muted">{words}</span>;

// AnswerConfirm is the pane's head over the questions and over the comments, the same on both: how what the reader
// wrote stands with the agent (standing), in one line, and under it what to do. A box is what to do now; words under
// the line are for later, or for when the agent does nothing. While agents wait for answers, it gives the button that
// tells them the answers are given
export function AnswerConfirm({ page, slug, held, onConfirm }: AnswerConfirmProps) {
  // Drawn anew every minute, a time of today gets its date once the day changes
  useMinute();
  const at = standing(page);
  if (!at) return null;
  // The words to tell the agent, under lead
  const tell = (lead: MessageKey) => (
    <>
      {t(lead)}
      <br />
      <TellAgent id="answers-say" slug={slug} />
    </>
  );
  const states: Record<Standing['state'], AnswerStateProps> = {
    untold: { mark: 'untold', name: t('ui_answer_state_untold'), box: tell('ui_answer_state_tell') },
    todo: {
      mark: 'none',
      name: t('ui_answer_state_todo', at.left),
      about: t(page.waitAnswers === true ? 'ui_answer_state_todo_about' : 'ui_answer_state_todo_tell'),
    },
    ready: {
      mark: 'none',
      name: t('ui_answer_state_ready'),
      // A comment may wait for its reply with no agent waiting
      about: at.reply ? (
        <>
          {t('ui_answer_state_ready_about')}
          <br />
          {tell('ui_answer_state_reply_tell')}
        </>
      ) : (
        t('ui_answer_state_ready_about')
      ),
      // The server's count, unknown from a write till it tells it again
      side:
        page.answered === true ? (
          <Button
            id="answers-confirm-button"
            kind="primary"
            onClick={() => void pressOnce('answers:confirm', String(page.version), onConfirm)}
          >
            {t('ui_answer_confirm')}
          </Button>
        ) : undefined,
    },
    waiting: {
      mark: 'waiting',
      name: t('ui_answer_state_waiting'),
      side: time(t('ui_answer_state_confirmed_at', clock(page.confirmedAt ?? ''))),
      about: tell('ui_answer_state_waiting_tell'),
    },
    replying: {
      mark: 'waiting',
      name: t('ui_answer_state_replying'),
      side: page.readAt ? time(t('ui_answer_state_read_at', clock(page.readAt))) : undefined,
      // While agents wait, its read of what is not confirmed is not told: it may not have read it
      about: page.read === 'read' ? t('ui_answer_state_read_about') : tell('ui_answer_state_reply_tell'),
    },
    read: {
      mark: 'read',
      name: t('ui_answer_state_read'),
      side: page.readAt ? time(clock(page.readAt)) : undefined,
      about: t('ui_answer_state_read_about'),
    },
  };
  // As much space over the line as over the pane's title, from the bar's line, and under what is under it: 8px each
  return (
    <fieldset
      id="answers-confirm"
      disabled={held}
      data-confirmed={page.confirmed}
      data-read={page.read ?? ''}
      data-state={at.state}
      className="m-0 min-w-0 flex-none border-0 border-b border-line px-4 py-2"
    >
      <AnswerState {...states[at.state]} />
    </fieldset>
  );
}
