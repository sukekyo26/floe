import { t } from '@/lib/t';

// TellAgent is the words to tell the agent once answers it read changed, of the page slug, on a line of their own in
// bold, as most readers skim the rest
export function TellAgent({ id, slug }: { readonly id: string; readonly slug: string }) {
  return (
    <strong id={id} className="text-fg">
      {t('ui_answer_unconfirm_say', slug)}
    </strong>
  );
}
