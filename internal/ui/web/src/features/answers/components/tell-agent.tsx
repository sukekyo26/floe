import { t } from '@/lib/t';

// TellAgent is the words to tell the agent of the page slug, on a line of their own in bold, as most readers skim the
// rest: that answers it read changed, or, with query, that the user asked back and waits for its reply
export function TellAgent({
  id,
  slug,
  query,
}: {
  readonly id: string;
  readonly slug: string;
  readonly query?: boolean;
}) {
  return (
    <strong id={id} className="text-fg">
      {t(query ? 'ui_answer_query_say' : 'ui_answer_unconfirm_say', slug)}
    </strong>
  );
}
