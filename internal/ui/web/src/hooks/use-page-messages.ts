import { useEffect, useEffectEvent, type RefObject } from 'react';

import { freeToOpen } from '@/lib/modals';
import { newKey } from '@/lib/press-rest';
import { go, here } from '@/lib/url';
import type { ReadMark } from '@/types/page';
import { pageMessage, type FrameKind } from '@/utils/page-message';

export interface PageMessageCalls {
  // givenPath is the path this page gave the iframe now, null for none
  givenPath: () => string | null;
  // shown tells the iframe is on the screen now; left out, it always is
  shown?: () => boolean;
  // keys are the screen's table of keys (pageMessage passes those of PAGE_KEYS alone)
  keys: ReadonlySet<string>;
  onKey: (key: string) => void;
  onOpen?: (href: string) => void;
  onChanged?: () => void;
  onHash?: (hash: string) => void;
  onServed?: (mark: ReadMark) => void;
  onAskOpen?: (id: string) => void;
  onAskLeft?: () => void;
  // choosing tells the reader is choosing a place to comment on (pageMessage takes commentOpen and Escape then alone)
  choosing?: () => boolean;
  onCommentOpen?: (pointer: string) => void;
  onCommentEnd?: () => void;
}

// usePageMessages takes the messages of the page in frame (pageMessage decides), and tells the page, each time it is
// loaded, that its frame takes its keys (pageKeysWanted: a page passes none to a frame that does not)
export function usePageMessages(
  frame: RefObject<HTMLIFrameElement | null>,
  kind: FrameKind,
  calls: PageMessageCalls,
): void {
  const onMessage = useEffectEvent((e: MessageEvent) => {
    const f = frame.current;
    const actions = pageMessage(e.data, {
      frame: kind,
      fromShown: f !== null && e.source === f.contentWindow && (calls.shown?.() ?? true),
      origin: e.origin,
      givenPath: calls.givenPath(),
      focused: f !== null && document.activeElement === f,
      modalOpen: !freeToOpen(),
      keys: calls.keys,
      here: here().origin,
      choosing: calls.choosing?.() ?? false,
    });
    for (const action of actions) {
      if (action.kind === 'key') {
        // Not back to the iframe when a modal it opened closes: there a page would send on for good, where it takes
        // the focus itself only with the user's activation (pageMessage's LIMIT)
        f?.blur();
        newKey();
        calls.onKey(action.key);
      } else if (action.kind === 'open') {
        if (calls.onOpen) calls.onOpen(action.href);
        else go(action.href);
      } else if (action.kind === 'changed') calls.onChanged?.();
      else if (action.kind === 'hash') calls.onHash?.(action.hash);
      else if (action.kind === 'askOpen') calls.onAskOpen?.(action.id);
      else if (action.kind === 'askLeft') calls.onAskLeft?.();
      else if (action.kind === 'commentOpen') calls.onCommentOpen?.(action.pointer);
      else if (action.kind === 'commentEnd') calls.onCommentEnd?.();
      else calls.onServed?.(action.mark);
    }
  });
  const onLoad = useEffectEvent(() => {
    // The page is sandboxed, of origin null: * is the one way to reach it
    frame.current?.contentWindow?.postMessage({ pageKeysWanted: true }, '*');
  });
  useEffect(() => {
    const f = frame.current;
    const message = (e: MessageEvent) => {
      onMessage(e);
    };
    const load = () => {
      onLoad();
    };
    window.addEventListener('message', message);
    f?.addEventListener('load', load);
    return () => {
      window.removeEventListener('message', message);
      f?.removeEventListener('load', load);
    };
  }, [frame]);
}
