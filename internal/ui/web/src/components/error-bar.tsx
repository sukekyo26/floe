import { NoteBox } from '@/components/note-box';
import { useStore } from '@/hooks/use-store';
import { notice as pageNotice, type Notice } from '@/stores/notice';

// ErrorBar says the page's one mistake under the bar, on the list and in the frame alike. It stands outside the
// screen's DrawGuard, so that a draw that throws leaves it to say so
export function ErrorBar({ notice = pageNotice }: { readonly notice?: Notice }) {
  const { message } = useStore(notice.said);
  // Its own box, always there: a modal open moves #error out of it and back into it (useMovedOverlay), so that what
  // React puts beside the box never stands on the element moved
  return (
    <div data-home="error" className="contents">
      <NoteBox id="error" tone="mistake" alert hidden={!message} place="mx-4 mt-3">
        {message}
      </NoteBox>
    </div>
  );
}
