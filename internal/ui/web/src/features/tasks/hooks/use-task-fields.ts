import { useLayoutEffect, useRef } from 'react';

import { t } from '@/lib/t';

// useTaskFields is the name and title fields of a modal that names a task. Their blank marks go as the modal opens, and
// the title's as it hides: a field hidden still marked would stop every save, the browser's check failing on what
// cannot be seen. readError is why tasks.json could not be read, '' when it was
export function useTaskFields(
  open: object | null,
  titleShown: boolean,
  readError: string,
  setError: (words: string) => void,
) {
  const nameField = useRef<HTMLInputElement>(null);
  const titleField = useRef<HTMLInputElement>(null);
  useLayoutEffect(() => {
    if (open === null) return;
    nameField.current?.setCustomValidity('');
    titleField.current?.setCustomValidity('');
  }, [open]);
  useLayoutEffect(() => {
    if (!titleShown) titleField.current?.setCustomValidity('');
  }, [titleShown]);

  // Whether the form may be sent: tasks.json read, as there is no saying whether the task is there without it, and no
  // field required that has spaces alone, which required lets through. The words typed stay, marked until typed again
  const ready = (): boolean => {
    if (readError) {
      setError(t('ui_tasks_failed', readError));
      return false;
    }
    const blank = [nameField.current, titleShown ? titleField.current : null].find(
      (input) => input !== null && !input.value.trim(),
    );
    if (!blank) return true;
    blank.setCustomValidity(t('ui_field_blank'));
    blank.reportValidity();
    return false;
  };

  const clearMark = (e: { currentTarget: HTMLInputElement }) => {
    e.currentTarget.setCustomValidity('');
  };

  return { nameField, titleField, ready, clearMark };
}
