import { open, type Answers } from '@/features/answers/stores/answers';
import type { ReadMark } from '@/types/page';

export type Post = (data: object) => void;

export interface AskLink {
  // served is told the page in the frame was served at mark, post reaching it; answerable tells the frame answers it
  served: (slug: string, mark: ReadMark, post: Post, answerable: boolean) => void;
  // left is told the page was left (askLeft): what was served is no more there
  left: () => void;
  // show brings question id into sight in the page served, if it is still there
  show: (id: string) => void;
  // pane tells whether the pane is open, which the page's buttons show (askPane), now and to the next page served
  pane: (open: boolean) => void;
}

// createAskLink tells the page in the frame what it may show of the pane: the questions to answer (askMarks), whether
// the pane is open (askPane), and the one to bring into sight (askShow). All go to the document last served at the
// version the pane holds, once its questions are read, and to nothing once it is left or another is served meanwhile
// (ui.md)
export function createAskLink(answers: Pick<Answers, 'state' | 'load'>): AskLink {
  let post: Post | null = null;
  let turn = 0;
  let opened = false;
  return {
    served: (slug, mark, to, answerable) => {
      const mine = ++turn;
      post = null;
      if (!answerable) return;
      void (async () => {
        const now = answers.state.get();
        if (now.slug !== slug || now.page?.version !== mark.n) await answers.load(slug);
        const got = answers.state.get();
        if (mine !== turn || got.slug !== slug || got.page?.version !== mark.n) return;
        post = to;
        const marks = open(got.page).map((q) => q.id);
        if (marks.length > 0) to({ askMarks: marks, askPane: opened });
      })();
    },
    left: () => {
      turn++;
      post = null;
    },
    pane: (to) => {
      opened = to;
      post?.({ askPane: to });
    },
    show: (id) => {
      post?.({ askShow: id });
    },
  };
}
