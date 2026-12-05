import { AskDialog } from '@/components/ask-dialog';
import { TaskSetIcon } from '@/components/icons';
import { moveAsk as ask0, type MoveAsk } from '@/features/tasks/stores/move-ask';
import { t } from '@/lib/t';

// MoveDialog is the move's question, over the modal that asked it: No writes nothing
export function MoveDialog({ ask = ask0 }: { readonly ask?: MoveAsk }) {
  return (
    <AskDialog
      id="move"
      ask={ask}
      icon={<TaskSetIcon />}
      title={t('ui_task_move_ask')}
      lead={(asking) => asking.lead}
      no="ui_no"
      yes="ui_yes"
    />
  );
}
