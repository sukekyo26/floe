import { describe, expect, it } from 'vitest';

import { movesFrom } from '@/lib/task-move';

describe(movesFrom, () => {
  it('is the task the page would leave, none when on none or on the one named', () => {
    expect.assertions(3);
    expect(movesFrom({}, 'S1')).toBe('');
    expect(movesFrom({ task: { name: 'S1' } }, ' S1')).toBe('');
    expect(movesFrom({ task: { name: 'S2' } }, 'S1')).toBe('S2');
  });
});
