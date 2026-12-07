import { stateWord } from '@/features/tasks/utils/kin-forms';
import { t } from '@/lib/t';
import type { TasksAnswer, TasksChange } from '@/lib/tasks';
import type { Page } from '@/types/page';
import type { TaskOf } from '@/types/task';
import { taskHref } from '@/utils/page-urls';
import { leftPlace } from '@/lib/task-move';

// setBody is what Set the task says of the task named, as the modal shows it (shown): one there by its rev, a new one
// with its title
export const setBody = (shown: TaskOf | undefined, title: string): TasksChange =>
  shown ? { new: false, rev: shown.rev } : { new: true, title: title.trim() };

// What Set the task says once the page is put: saved, where it stays on the task it opened on, else a link to the task
export type SetSaid = { text: string } | { link: string; href: string };

// setSaid is what is said once the page is put on name: the task it left as the write found it, the state it comes to
// be under (the task's as shown, or a new task's), and the name it was opened with (opened)
export function setSaid(
  page: Pick<Page, 'taskProject'>,
  name: string,
  opened: string,
  answer: Pick<TasksAnswer, 'pages'>,
  state: string,
): SetSaid {
  const to = name.trim();
  const off = answer.pages[0];
  if (!off?.offTask && to === opened) return { text: t('ui_saved') };
  const link = off?.offTask
    ? t('ui_task_put_moved', leftPlace(off.offTask, off.offCategory), to, stateWord(state))
    : t('ui_task_put', to, stateWord(state));
  return { link, href: taskHref({ project: page.taskProject, name: to }) };
}
