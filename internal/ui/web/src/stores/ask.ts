import { createStore, type Store } from '@/lib/store';

export interface Ask<T> {
  // asking is what the question says while it is asked, null when none is
  asking: Store<T | null>;
  // ask asks the question what says, answered as it closes
  ask: (what: T) => Promise<boolean>;
  // answer is the question's answer as it closes, however it closes; a second answer does nothing
  answer: (yes: boolean) => void;
}

// createAsk is a question asked in a modal (AskDialog) before a write, answered yes or no as it closes
export function createAsk<T>(): Ask<T> {
  const asking = createStore<T | null>(null);
  let answered: ((yes: boolean) => void) | null = null;
  return {
    asking,
    ask: (what) => {
      asking.set(what);
      return new Promise((resolve) => {
        answered = resolve;
      });
    },
    answer: (yes) => {
      const resolve = answered;
      answered = null;
      asking.set(null);
      resolve?.(yes);
    },
  };
}
