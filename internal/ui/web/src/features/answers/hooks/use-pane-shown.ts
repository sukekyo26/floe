import { useCallback } from 'react';

import type { Answers } from '@/features/answers/stores/answers';
import { useMedia } from '@/hooks/use-media';
import { useStore } from '@/hooks/use-store';
import { ONE_COLUMN } from '@/lib/platform';

// usePaneShown is whether the answers' pane is shown, and show, which opens or closes it: over the page in a narrow
// window (up, kept nowhere), beside it otherwise (the side kept in the browser)
export function usePaneShown(answers: Answers) {
  const side = useStore(answers.pane.side());
  const up = useStore(answers.up);
  const narrow = useMedia(ONE_COLUMN);
  const show = useCallback(
    (open: boolean) => {
      if (narrow) answers.up.set(open);
      else answers.fold(!open);
    },
    [narrow, answers],
  );
  return { side, up, narrow, shown: narrow ? up : side.open, show };
}
