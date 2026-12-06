import type { IconsFound } from '@/features/help/api/help';
import { createStore, type Store } from '@/lib/store';
import { messageOf } from '@/utils/errors';

// What a search has come to: none sent, sent and not answered, found, or the words of why not
export type Search =
  | { kind: 'none' }
  | { kind: 'going' }
  | { kind: 'found'; found: IconsFound }
  | { kind: 'failed'; said: string };

export interface IconSearch {
  state: Store<Search>;
  // ask searches set for words: none sent for no words, which drops an answer still to come as a later ask does, and the
  // answer of an ask since gone dropped
  ask: (set: string, words: string) => Promise<void>;
}

export function createIconSearch(search: (set: string, words: string) => Promise<IconsFound>): IconSearch {
  const state = createStore<Search>({ kind: 'none' });
  let asked = 0;
  return {
    state,
    ask: async (set, words) => {
      const at = ++asked;
      if (!words.trim()) {
        state.set({ kind: 'none' });
        return;
      }
      state.set({ kind: 'going' });
      try {
        const found = await search(set, words);
        if (asked === at) state.set({ kind: 'found', found });
      } catch (err) {
        if (asked === at) state.set({ kind: 'failed', said: messageOf(err) });
      }
    },
  };
}
