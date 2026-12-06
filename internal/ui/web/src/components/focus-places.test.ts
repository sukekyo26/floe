import { describe, expect, it, onTestFinished, vi } from 'vitest';

import { backToRow, barMenuId, prepareArchive, rowMenuId } from '@/components/focus-places';
import { testBoot } from '@/components/test-boot';
import { getBoot, setBoot } from '@/config/boot';
import { testLocation } from '@/lib/test-location';
import type { ListQuery } from '@/stores/list-query';
import type { Order } from '@/stores/order';

describe(rowMenuId, () => {
  it('names a row’s menu by its page’s slug, so that a page renamed is found under its new one', () => {
    expect.assertions(1);
    expect([rowMenuId('a'), rowMenuId('b-2')]).toStrictEqual(['more:a', 'more:b-2']);
  });
});

describe(barMenuId, () => {
  it('names a bar’s menu by the bar, as BarActions draws it', () => {
    expect.assertions(1);
    expect(barMenuId('find-actions')).toBe('bar:find-actions');
  });
});

// A task screen at search, rows a and b on #list: [the row Escape focuses on a's way back from its archive, whether the
// focus goes back to the task gone back to from]
const TASK_SCREENS: readonly (readonly [string, string, boolean])[] = [
  ['?project=p&task=T', 'entry:a', false],
  ['?project=p', 'entry:b', true],
];

function onTaskScreen(search: string): [string, boolean] {
  onTestFinished(() => {
    vi.unstubAllGlobals();
    testBoot();
  });
  testBoot();
  setBoot({ ...getBoot(), screen: 'tasks' });
  const sought: string[] = [];
  const li = (key: string) => ({ getAttribute: () => key, querySelector: () => ({}) });
  testLocation(`http://x/${search}`);
  // Nothing is found, so nothing is an element to focus
  vi.stubGlobal('HTMLElement', Object);
  vi.stubGlobal('CSS', { escape: (s: string) => s });
  vi.stubGlobal('document', {
    querySelectorAll: () => [li('entry:a'), li('entry:b')],
    querySelector: (selector: string) => {
      sought.push(selector);
      return null;
    },
  });
  prepareArchive('a').escape();
  const from = { taken: false };
  backToRow({
    query: {
      takeFrom: () => {
        from.taken = true;
        return null;
      },
    } as unknown as ListQuery,
    order: { takeCameFrom: () => null } as unknown as Order,
  });
  return [/data-key="([^"]+)"/.exec(sought[0] ?? '')?.[1] ?? '', from.taken];
}

describe(prepareArchive, () => {
  it('reads from the URL whether the screen is a task’s page or the task list', () => {
    expect.assertions(1);
    expect(TASK_SCREENS.map(([search]) => onTaskScreen(search))).toStrictEqual(
      TASK_SCREENS.map(([, row, taken]) => [row, taken]),
    );
  });
});
