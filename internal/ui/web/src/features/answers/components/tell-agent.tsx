import { t } from '@/lib/t';

// TellAgent is the words to tell the agent of the page slug, the same whatever the reader wrote, as it reads it all by
// one command: on a line of their own in bold, as most readers skim the rest
export function TellAgent({ id, slug }: { readonly id: string; readonly slug: string }) {
  return (
    <strong id={id} className="text-fg">
      {t('ui_answer_say', slug)}
    </strong>
  );
}
