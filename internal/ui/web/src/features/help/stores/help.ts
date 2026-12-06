import { readHelp as readHelpOf, type HelpRead } from '@/features/help/api/help';
import { client } from '@/lib/api-client';
import { createStore, type Store } from '@/lib/store';
import { t } from '@/lib/t';
import { messageOf } from '@/utils/errors';

// The help's lists as opened: which opening this is, what was read, and why they could not be read
export interface HelpState {
  opened: number;
  read: HelpRead | null;
  failed: string;
}

export interface HelpLists {
  state: Store<HelpState>;
  // open reads the lists anew; an answer of an opening since gone is dropped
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
      state.set({ opened, read: null, failed: '' });
      try {
        const read = await readHelp();
        if (state.get().opened === opened) state.set({ ...state.get(), read });
      } catch (err) {
        if (state.get().opened !== opened) return;
        state.set({
          ...state.get(),
          failed: t('ui_help_lists_failed', messageOf(err)),
        });
      }
    },
  };
}

export const helpLists = createHelpLists();
