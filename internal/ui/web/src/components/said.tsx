// Said is a refusal under a control, red, read out as it comes and hidden while it says nothing: kept in the page while
// empty, for a screen reader to hear the words once they come
export function Said({ id, said }: { readonly id: string; readonly said: string }) {
  return (
    <p id={id} aria-live="polite" className="m-0 font-normal text-danger empty:hidden">
      {said}
    </p>
  );
}
