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
  // choose tells whether the reader chooses a place to comment on (commentMarks), now and to the next page served
  choose: (on: boolean) => void;
  // pick names the place the pane writes a comment on, null for none (commentPicked), now and to the next page served
  pick: (pointer: string | null) => void;
  // showPlace brings the place of pointer into sight in the page served (commentShow)
  showPlace: (pointer: string) => void;
}

// createAskLink tells the page in the frame what it may show of the pane: the questions to answer (askMarks), whether
// the pane is open (askPane), and the one to bring into sight (askShow); of a page that takes comments, whether a place
// is chosen (commentMarks), the one written on (commentPicked) and the one to bring into sight (commentShow). All go to
// the document last served at the version the pane holds, once its questions are read, and to nothing once it is left
// or another is served meanwhile (ui.md)
export function createAskLink(answers: Pick<Answers, 'state' | 'load'>): AskLink {
  let post: Post | null = null;
  // comments is post while the page served takes comments, null else
  let comments: Post | null = null;
  let turn = 0;
  let opened = false;
  let choosing = false;
  let picked: string | null = null;
  // shown is a show pressed while the page served is read (reading), sent once it is: of a question (askShow) or of a
  // place (commentShow); dropped as the read ends otherwise
  let reading = false;
  let shown: { askShow: string } | { commentShow: string } | null = null;
  const take = () => {
    const was = shown;
    shown = null;
    return was;
  };
  return {
    served: (slug, mark, to, answerable) => {
      const mine = ++turn;
      post = null;
      comments = null;
      reading = answerable;
      shown = null;
      if (!answerable) return;
      void (async () => {
        const now = answers.state.get();
        if (now.slug !== slug || now.page?.version !== mark.n) await answers.load(slug);
        if (mine !== turn) return;
        reading = false;
        const late = take();
        const got = answers.state.get();
        if (got.slug !== slug || got.page?.version !== mark.n) return;
        post = to;
        const marks = open(got.page).map((q) => q.id);
        if (marks.length > 0) to({ askMarks: marks, askPane: opened });
        if (got.page.commentable === 'yes') {
          comments = to;
          to({ commentMarks: choosing, commentPicked: picked });
        }
        if (late && ('askShow' in late || comments)) to(late);
      })();
    },
    left: () => {
      turn++;
      post = null;
      comments = null;
      reading = false;
      shown = null;
    },
    pane: (to) => {
      opened = to;
      post?.({ askPane: to });
    },
    show: (id) => {
      if (post) post({ askShow: id });
      else if (reading) shown = { askShow: id };
    },
    choose: (on) => {
      choosing = on;
      comments?.({ commentMarks: on });
    },
    pick: (pointer) => {
      picked = pointer;
      comments?.({ commentPicked: pointer });
    },
    showPlace: (pointer) => {
      if (comments) comments({ commentShow: pointer });
      else if (reading) shown = { commentShow: pointer };
    },
  };
}
