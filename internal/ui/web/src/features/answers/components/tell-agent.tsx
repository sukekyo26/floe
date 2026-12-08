import { t } from '@/lib/t';

// TellAgent is the words to tell the agent of the page slug, on a line of their own in bold, as most readers skim the
// rest: that answers it read changed, or that the user asked back (query) or commented (comment) and waits for its reply
export function TellAgent({
  id,
  slug,
  query,
  comment,
}: {
  readonly id: string;
  readonly slug: string;
  readonly query?: boolean;
  readonly comment?: boolean;
}) {
  return (
    <strong id={id} className="text-fg">
      {t(comment ? 'ui_comment_say' : query ? 'ui_answer_query_say' : 'ui_answer_unconfirm_say', slug)}
    </strong>
  );
}
