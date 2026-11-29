import type { Client } from '@/lib/api-client';
import { t } from '@/lib/t';
import type { KitEntry, Mistake } from '@/types/kit';

// HelpRead is GET /api/help: the templates, parts and themes floe draws with now, as floe template list, floe part list
// and floe theme list list them; the folders one's own are read from; drawing, what keeps one's own from being read
export interface HelpRead {
  templates: KitEntry[];
  parts: KitEntry[];
  themes: KitEntry[];
  dirs: { templates: string; parts: string; themes: string };
  drawing?: { mistakes?: Mistake[]; failure?: string };
}

// readHelp reads the help's lists, throwing what keeps them from being read
export async function readHelp(client: Client): Promise<HelpRead> {
  const res = await client.api('/api/help');
  if (!res.ok) throw new Error(t('ui_http_error', await res.text(), res.status));
  return (await res.json()) as HelpRead;
}
