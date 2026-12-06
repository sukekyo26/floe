import { describe, expect, it } from 'vitest';

import { testBoot } from '@/components/test-boot';
import { searchIcons } from '@/features/help/api/help';
import type { Client } from '@/lib/api-client';

const answering = (api: Client['api']): Client => ({ api }) as Client;

describe(searchIcons, () => {
  it('tells a search with no answer as a failure, and the server’s refusal in its words with its status', async () => {
    expect.assertions(2);
    testBoot();
    await expect(
      searchIcons(
        answering(() => Promise.reject(new TypeError('Failed to fetch'))),
        'aws',
        'lambda',
      ),
    ).rejects.toThrow('ui_help_icons_failed:Failed to fetch');
    await expect(
      searchIcons(
        answering(() => Promise.resolve(new Response('run floe icons fetch aws', { status: 400 }))),
        'aws',
        'x',
      ),
    ).rejects.toThrow(/^ui_http_error:run floe icons fetch aws$/);
  });
});
