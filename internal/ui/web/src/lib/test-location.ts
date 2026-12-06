import { onTestFinished, vi } from 'vitest';

// testLocation stands in for this tab's window at href, as lib/url reads and leaves it, the rest of the window node's
// own: each way it is left goes into the list returned (assign, replace, reload, replaceState), in order.
// The window before it comes back when the test ends, failed or not
export function testLocation(href = 'http://127.0.0.1:7325/'): string[] {
  const was = Object.getOwnPropertyDescriptor(globalThis, 'window');
  onTestFinished(() => {
    if (was) Object.defineProperty(globalThis, 'window', was);
    else Reflect.deleteProperty(globalThis, 'window');
  });
  const { host, origin, pathname, search, hash } = new URL(href);
  const calls: string[] = [];
  const location = {
    href,
    host,
    origin,
    pathname,
    search,
    hash,
    assign: (to: string) => calls.push(`assign ${to}`),
    replace: (to: string) => calls.push(`replace ${to}`),
    reload: () => calls.push('reload'),
  };
  const history = {
    state: null,
    replaceState: (_data: unknown, _unused: string, to: string) => calls.push(`replaceState ${to}`),
  };
  vi.stubGlobal('window', Object.assign(Object.create(globalThis) as object, { location, history }));
  return calls;
}
