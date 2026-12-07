import { stateWord, t } from '@/lib/t';
import type { Page } from '@/types/page';

// leftPlace is where a page was, as said of it: its task, and the category on it when it had one
export const leftPlace = (task: string, category: string | undefined): string =>
  category ? t('ui_page_from_task_category', task, category) : task;

// movedSaid is what is said of a page the write found on task offTask (its offCategory) and put on task to, under state
export const movedSaid = (offTask: string, offCategory: string | undefined, to: string, state: string): string =>
  t('ui_task_put_moved', leftPlace(offTask, offCategory), to, stateWord(state));

// moveLead is what the move's question says of the page as the list has it now (listed), put on the task to
export function moveLead(listed: Pick<Page, 'slug' | 'title' | 'task'>, to: string): string {
  const from = listed.task?.name?.trim() ?? '';
  return t('ui_task_move_lead', listed.title ?? listed.slug, leftPlace(from, listed.task?.category), to.trim(), from);
}

// movesFrom is the task a page is on, as the list has it, that putting it on to would take it off: '' when none, as on
// none or on that one
export function movesFrom(listed: Pick<Page, 'task'>, to: string): string {
  const from = listed.task?.name?.trim() ?? '';
  return from === to.trim() ? '' : from;
}
