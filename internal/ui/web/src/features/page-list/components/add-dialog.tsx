import { useState } from 'react';

import { Button } from '@/components/button';
import { Dialog, DialogActions, DialogClose, DialogHead } from '@/components/dialog';
import { InputBlock, TEXT } from '@/components/input-block';
import { LinkMark } from '@/components/icons';
import { NoteBox } from '@/components/note-box';
import { addLink as pageAddLink, type AddLink, type AddValues } from '@/features/page-list/stores/add-link';
import { useHold } from '@/hooks/use-hold';
import { useStore } from '@/hooks/use-store';
import { t } from '@/lib/t';

export interface AddDialogProps {
  readonly open: boolean;
  readonly onClosed: () => void;
  readonly add?: AddLink;
}

// AddDialog registers a file or a folder by its path: the server tells one from the other. A refusal is said in the
// modal, which stays open; what was typed stays as it closes unsent
export function AddDialog({ open, onClosed, add = pageAddLink }: AddDialogProps) {
  const hold = useHold();
  const values = useStore(add.values);
  const [error, setError] = useState('');
  const [wasOpen, setWasOpen] = useState(open);
  if (open !== wasOpen) {
    setWasOpen(open);
    if (open) setError('');
  }
  const field = (key: keyof AddValues) => ({
    value: values[key],
    autoComplete: 'off',
    onChange: (e: { target: { value: string } }) => {
      add.values.set({ ...add.values.get(), [key]: e.target.value });
    },
  });
  return (
    <Dialog id="add-dialog" open={open} onClosed={onClosed} hold={hold} labelledBy="add-title">
      <form
        id="add"
        className="grid gap-4"
        onSubmit={(e) => {
          e.preventDefault();
          void add.send(hold.whileHeld, onClosed).then((sent) => {
            if (sent && !sent.added) setError(t('ui_add_failed', sent.reason));
          });
        }}
      >
        <DialogHead icon={<LinkMark />} titleId="add-title" title={t('ui_add_link')} lead={t('ui_add_lead')} />
        <InputBlock id="add-path" label={t('ui_add_path')}>
          {(f) => (
            <input
              id={f.id}
              data-testid="path"
              className={`${TEXT} font-mono`}
              required
              // The field the modal focuses as it opens (Dialog)
              data-autofocus=""
              spellCheck={false}
              placeholder="/home/you/project/coverage/index.html"
              aria-describedby={f.describedBy}
              {...field('path')}
            />
          )}
        </InputBlock>
        <InputBlock id="add-slug" label={t('ui_slug')} optional hint={t('ui_add_slug_hint')}>
          {(f) => (
            <input
              id={f.id}
              data-testid="text"
              className={`${TEXT} font-mono`}
              spellCheck={false}
              pattern="[a-z0-9]([a-z0-9\-]{0,62}[a-z0-9])?"
              title={t('ui_slug_rule')}
              placeholder={t('ui_add_slug_placeholder')}
              aria-describedby={f.describedBy}
              {...field('slug')}
            />
          )}
        </InputBlock>
        <InputBlock id="add-desc" label={t('ui_description')} optional>
          {(f) => (
            <input
              id={f.id}
              data-testid="text"
              className={TEXT}
              aria-describedby={f.describedBy}
              {...field('description')}
            />
          )}
        </InputBlock>
        <NoteBox id="add-error" tone="mistake" alert hidden={!error}>
          {error}
        </NoteBox>
        <DialogActions>
          <DialogClose id="add-cancel" words="ui_cancel" />
          <Button id="add-submit" kind="primary" type="submit">
            {t('ui_add')}
          </Button>
        </DialogActions>
      </form>
    </Dialog>
  );
}
