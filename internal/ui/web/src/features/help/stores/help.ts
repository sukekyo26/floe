import { readHelp as readHelpOf, type HelpRead } from '@/features/help/api/help';
import { client } from '@/lib/api-client';
import { createStore, type Store } from '@/lib/store';
import { t } from '@/lib/t';

// The help's lists as opened: which opening this is, what was read, and why they could not be read
export interface HelpState {
  opened: number;
  read: HelpRead | null;
  failed: string;
}

export interface HelpLists {
  state: Store<HelpState>;
  // open reads the lists anew, those read before shown until then; an answer of an opening since gone is dropped
  open: () => Promise<void>;
}

interface Deps {
  readHelp?: () => Promise<HelpRead>;
}

export function createHelpLists({ readHelp = () => readHelpOf(client) }: Deps = {}): HelpLists {
  const state = createStore<HelpState>({ opened: 0, read: null, failed: '' });
  return {
    state,
    open: async () => {
      const opened = state.get().opened + 1;
      state.set({ opened, read: state.get().read, failed: '' });
      try {
        const read = await readHelp();
        if (state.get().opened === opened) state.set({ ...state.get(), read });
      } catch (err) {
        if (state.get().opened !== opened) return;
        state.set({
          ...state.get(),
          read: null,
          failed: t('ui_help_lists_failed', err instanceof Error ? err.message : String(err)),
        });
      }
    },
  };
}

export const helpLists = createHelpLists();
