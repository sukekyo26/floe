import { useRef, type ReactNode } from 'react';

import { Button } from '@/components/button';
import { Dialog, DialogActions, DialogClose, DialogHead, useDialog } from '@/components/dialog';
import { useStore } from '@/hooks/use-store';
import { t } from '@/lib/t';
import type { Ask } from '@/stores/ask';
import type { MessageKey } from '@/types/messages.gen';

// Yes closes the question as its close buttons do, the answer yes
function AskYes({ id, words, onYes }: { readonly id: string; readonly words: MessageKey; readonly onYes: () => void }) {
  const { close } = useDialog();
  return (
    <Button
      id={id}
      kind="primary"
      onClick={() => {
        onYes();
        close();
      }}
    >
      {t(words)}
    </Button>
  );
}

interface AskDialogProps<T> {
  // id names the modal <id>-dialog, its title, lead and buttons <id>-title, <id>-lead, <id>-no and <id>-yes
  readonly id: string;
  readonly ask: Pick<Ask<T>, 'asking' | 'answer'>;
  readonly icon: ReactNode;
  readonly title: string;
  readonly lead: (asking: T) => ReactNode;
  readonly no: MessageKey;
  readonly yes: MessageKey;
}

// AskDialog is a question asked before a write, over what asked it: No (its close button, Escape, the backdrop), which
// has the focus, writes nothing. It answers as it closes, in the same task, so that what follows goes on at once
export function AskDialog<T>({ id, ask, icon, title, lead, no, yes }: AskDialogProps<T>) {
  const asking = useStore(ask.asking);
  const said = useRef(false);
  const answer = () => {
    ask.answer(said.current);
    said.current = false;
  };
  return (
    <Dialog
      id={`${id}-dialog`}
      open={asking !== null}
      // Closed from outside too (close() called on the element): No
      onClosed={answer}
      afterClose={() => {
        answer();
        return false;
      }}
      labelledBy={`${id}-title`}
      describedBy={`${id}-lead`}
    >
      <DialogHead
        icon={icon}
        titleId={`${id}-title`}
        title={title}
        lead={asking === null ? '' : lead(asking)}
        leadId={`${id}-lead`}
      />
      <DialogActions>
        <DialogClose words={no} focusOnOpen id={`${id}-no`} />
        <AskYes
          id={`${id}-yes`}
          words={yes}
          onYes={() => {
            said.current = true;
          }}
        />
      </DialogActions>
    </Dialog>
  );
}
