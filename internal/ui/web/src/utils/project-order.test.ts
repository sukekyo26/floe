import { describe, expect, it } from 'vitest';

import { shelfProjects } from '@/utils/project-order';

describe(shelfProjects, () => {
  const ranks = new Map([
    ['a', 0],
    ['b', 1],
    ['c', 2],
  ]);

  it.each([
    { there: ['a', 'c'], picked: '', names: ['a', 'c'] },
    { there: ['a', 'c'], picked: 'a', names: ['a', 'c'] },
    { there: ['a', 'c'], picked: 'gone', names: ['a', 'c', 'gone'] },
    { there: ['a', 'c', '/'], picked: 'gone', names: ['a', 'c', 'gone', '/'] },
    { there: ['a'], picked: '/', names: ['a', '/'] },
    { there: ['a', '/'], picked: '/', names: ['a', '/'] },
  ])('places $there with $picked picked as $names', ({ there, picked, names }) => {
    expect.assertions(1);
    expect(shelfProjects(ranks, new Set(there), picked)).toStrictEqual(names);
  });
});
