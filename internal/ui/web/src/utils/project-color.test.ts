import { describe, expect, it } from 'vitest';

import { PROJECT_COLORS, projectColor } from '@/utils/project-color';

describe(projectColor, () => {
  it('gives each of the first ten projects a colour of its own, repeats them from the eleventh, and none the faint one', () => {
    expect.assertions(4);
    const ranks = new Map(Array.from({ length: PROJECT_COLORS + 1 }, (_, i) => [`p${i}`, i]));
    expect(projectColor('p0', ranks)).toBe('var(--color-pc0)');
    expect(projectColor('p9', ranks)).toBe('var(--color-pc9)');
    expect(projectColor('p10', ranks)).toBe('var(--color-pc0)');
    expect(projectColor('gone', ranks)).toBe('var(--color-faint)');
  });
});
