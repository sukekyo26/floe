import { describe, expect, it, vi } from 'vitest';

import { setBoot, type Boot } from '@/config/boot';
import { createClient } from '@/lib/api-client';
import { readTasks } from '@/lib/tasks';

vi.stubGlobal('window', globalThis);

const answering = (res: Response) => () => Promise.resolve(res);

describe(readTasks, () => {
  it('tells a refusal in the server’s words alone, its status when they are none, keeping the body as read', async () => {
    expect.assertions(3);
    setBoot({ messages: { ui_http_status: 'HTTP %d' } } as unknown as Boot);
    const client = createClient();
    vi.stubGlobal('fetch', answering(new Response('tasks broken', { status: 500 })));
    await expect(readTasks(client, AbortSignal.timeout(1000))).resolves.toStrictEqual({
      error: 'tasks broken',
      tasks: {},
      raw: 'tasks broken',
    });
    vi.stubGlobal('fetch', answering(new Response('', { status: 500 })));
    await expect(readTasks(client, AbortSignal.timeout(1000))).resolves.toStrictEqual({
      error: 'HTTP 500',
      tasks: {},
      raw: '',
    });
    vi.stubGlobal('fetch', answering(new Response('{}')));
    await expect(readTasks(client, AbortSignal.timeout(1000))).resolves.toStrictEqual({
      error: '',
      tasks: {},
      raw: '{}',
    });
  });
});
