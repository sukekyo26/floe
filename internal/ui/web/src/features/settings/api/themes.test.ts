import { describe, expect, it } from 'vitest';

import { setBoot, type Boot } from '@/config/boot';
import type { Client } from '@/lib/api-client';
import { putPageTheme, putSettings } from '@/features/settings/api/themes';

const BOOT = {
  messages: {
    ui_http_error: '%s (%d)',
    ui_http_status: 'HTTP %d',
    ui_server_down: 'down',
    ui_theme_page_changed: 'changed',
    ui_theme_page_undrawn: 'undrawn',
  },
} as unknown as Boot;

const answering = (res: Response) => ({ api: () => Promise.resolve(res) }) as unknown as Client;
const throwing = (err: Error) => ({ api: () => Promise.reject(err) }) as unknown as Client;

describe(putSettings, () => {
  it('says a refusal in the server’s words, and never a write that failed as saved', async () => {
    expect.assertions(4);
    setBoot(BOOT);
    await expect(putSettings(answering(new Response(null, { status: 204 })), { taskMode: true })).resolves.toBe('');
    await expect(putSettings(answering(new Response('no', { status: 500 })), { taskMode: true })).resolves.toBe('no');
    await expect(putSettings(answering(new Response('', { status: 500 })), { taskMode: true })).resolves.toBe(
      'HTTP 500',
    );
    await expect(putSettings(throwing(new Error('')), { taskMode: true })).resolves.toBe('down');
  });
});

describe(putPageTheme, () => {
  it('says a page changed or not drawn in its own words, any other refusal in the server’s', async () => {
    expect.assertions(4);
    setBoot(BOOT);
    await expect(putPageTheme(answering(new Response('x', { status: 409 })), 's', 'a')).resolves.toBe('changed');
    await expect(putPageTheme(answering(new Response('x', { status: 400 })), 's', 'a')).resolves.toBe('undrawn');
    await expect(putPageTheme(answering(new Response('no', { status: 500 })), 's', 'a')).resolves.toBe('no');
    await expect(putPageTheme(throwing(new TypeError('Failed to fetch')), 's', 'a')).resolves.toBe('Failed to fetch');
  });
});
