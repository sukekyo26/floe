import { describe, expect, it } from 'vitest';

import { createTaskSetActs } from '@/features/tasks/stores/task-set';
import type { Page } from '@/types/page';

const page: Page = { slug: 'a', description: '', createdAt: '', updatedAt: '', taskProject: 'p', task: { name: 'S1' } };
const prepare = () => ({ done: () => undefined, away: () => undefined });

describe(createTaskSetActs, () => {
  it('takes the page off with no focus on its way back, the modal giving it', async () => {
    expect.assertions(1);
    const asked: unknown[] = [];
    const acts = createTaskSetActs({
      actions: {
        takeOff: (...args) => {
          asked.push(args);
          return Promise.resolve({ reason: '', toast: 7 });
        },
      },
    });
    await acts.takeOff(page, prepare);
    expect(asked).toStrictEqual([[page, prepare, { focus: false }]]);
  });
});
