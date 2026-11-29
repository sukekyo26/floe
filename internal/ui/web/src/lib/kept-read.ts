import { createStore, type Store } from '@/lib/store';

// A read made anew each opening: read is this opening's answer (null until it comes), kept the last answer read, shown
// while it is read again. A read that fails drops both: what was kept may no longer be so
export interface KeptState<R> {
  opened: number;
  read: R | null;
  kept: R | null;
  failed: string;
}

export interface KeptRead<R> {
  state: Store<KeptState<R>>;
  // open reads anew; the answer of an opening since gone is dropped
  open: () => Promise<void>;
}

// createKeptRead reads by read, a failure said by failedWords of why
export function createKeptRead<R>(read: () => Promise<R>, failedWords: (why: string) => string): KeptRead<R> {
  const state = createStore<KeptState<R>>({ opened: 0, read: null, kept: null, failed: '' });
  return {
    state,
    open: async () => {
      const opened = state.get().opened + 1;
      state.set({ ...state.get(), opened, read: null, failed: '' });
      let got: R;
      try {
        got = await read();
      } catch (err) {
        if (state.get().opened !== opened) return;
        const why = err instanceof Error ? err.message : String(err);
        state.set({ opened, read: null, kept: null, failed: failedWords(why) });
        return;
      }
      if (state.get().opened === opened) state.set({ ...state.get(), read: got, kept: got });
    },
  };
}
