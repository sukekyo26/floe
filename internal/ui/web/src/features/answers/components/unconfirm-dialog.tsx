import { AskDialog } from '@/components/ask-dialog';
import { AnswerIcon } from '@/components/icons';
import { unconfirmAsk } from '@/features/answers/stores/answers';
import { t } from '@/lib/t';

// UnconfirmDialog asks before an answer confirmed is changed: Cancel writes nothing, the card's choice kept
export function UnconfirmDialog() {
  return (
    <AskDialog
      id="unconfirm"
      ask={unconfirmAsk}
      icon={<AnswerIcon />}
      title={t('ui_answer_unconfirm_title')}
      lead={() => (
        <>
          {t('ui_answer_unconfirm_text')}
          <br />
          {t('ui_answer_unconfirm_then')}
        </>
      )}
      no="ui_answer_unconfirm_no"
      yes="ui_answer_unconfirm_yes"
    />
  );
}
