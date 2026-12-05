import { AskDialog } from '@/components/ask-dialog';
import { AnswerIcon } from '@/components/icons';
import { TellAgent } from '@/features/answers/components/tell-agent';
import { unconfirmAsk } from '@/features/answers/stores/answers';
import { t } from '@/lib/t';

// UnconfirmDialog asks before an answer confirmed is changed: Cancel writes nothing, the card's choice kept
// unconfirmLead says what the change does, then what to tell the agent after it, of the page slug
const unconfirmLead = (slug: string) => (
  <>
    {t('ui_answer_unconfirm_text')}
    <br />
    <br />
    <TellAgent id="unconfirm-say" slug={slug} />
  </>
);

export function UnconfirmDialog() {
  return (
    <AskDialog
      id="unconfirm"
      ask={unconfirmAsk}
      icon={<AnswerIcon />}
      title={t('ui_answer_unconfirm_title')}
      lead={unconfirmLead}
      no="ui_answer_unconfirm_no"
      yes="ui_answer_unconfirm_yes"
    />
  );
}
