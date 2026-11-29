import { describe, expect, it } from 'vitest';

import { keyGroups, openedOn, SECTIONS } from '@/features/help/utils/sections';

describe(openedOn, () => {
  it('opens the bar button on the screen section and ? on the shortcuts', () => {
    expect.assertions(5);
    expect(openedOn('list', 'screen')).toBe('pages');
    expect(openedOn('taskList', 'screen')).toBe('tasks');
    expect(openedOn('taskPage', 'screen')).toBe('tasks');
    expect(openedOn('frame', 'screen')).toBe('page');
    expect(openedOn('frame', 'keys')).toBe('keys');
  });
});

describe(keyGroups, () => {
  it('puts the screen group first', () => {
    expect.assertions(3);
    expect(keyGroups('list')).toStrictEqual(['list', 'tasks', 'frame']);
    expect(keyGroups('taskPage')).toStrictEqual(['tasks', 'list', 'frame']);
    expect(keyGroups('frame')).toStrictEqual(['frame', 'list', 'tasks']);
  });
});

describe('the sections', () => {
  it('lists each section once', () => {
    expect.assertions(1);
    expect(new Set(SECTIONS).size).toBe(SECTIONS.length);
  });
});
