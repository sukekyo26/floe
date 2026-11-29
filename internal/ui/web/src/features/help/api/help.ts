import type { Client } from '@/lib/api-client';
import { t } from '@/lib/t';
import type { KitEntry, Mistake } from '@/types/kit';

// HelpRead is GET /api/help: the templates, parts and themes floe draws with now, as floe template list, floe part list
// and floe theme list list them; the folders one's own are read from; drawing, what keeps one's own from being read
export interface HelpRead {
  templates: KitEntry[];
  parts: KitEntry[];
  themes: KitEntry[];
  icons: IconSet[];
  dirs: { templates: string; parts: string; themes: string };
  drawing?: { mistakes?: Mistake[]; failure?: string };
  // samples is what the samples are drawn of: the drawing read, and the theme of new pages a template's or part's is in
  samples: { drawing: string; theme: string };
}

// IconSet is an icon set as the server holds it, title what it is called: absent when it is not fetched, said why its
// index cannot be read ('' when it can)
export interface IconSet {
  set: string;
  title: string;
  about: string;
  builtin: boolean;
  version: string;
  count: number;
  absent: boolean;
  said: string;
}

// IconsFound is GET /api/icons: the first icons of total, or none, why there are none
export interface IconsFound {
  total: number;
  icons: { name: string; category: string; svg: string }[];
  none?: string;
}

// searchIcons searches a set for the icons whose names hold words, throwing the server's words when it refuses, and
// a failure said as such when there is no answer
export async function searchIcons(client: Client, set: string, words: string): Promise<IconsFound> {
  let res: Response;
  try {
    res = await client.api(`/api/icons?${new URLSearchParams({ set, q: words }).toString()}`);
  } catch (err) {
    throw new Error(t('ui_help_icons_failed', err instanceof Error ? err.message : String(err)), { cause: err });
  }
  if (!res.ok) throw new Error(await res.text());
  return (await res.json()) as IconsFound;
}

// readHelp reads the help's lists, throwing what keeps them from being read
export async function readHelp(client: Client): Promise<HelpRead> {
  const res = await client.api('/api/help');
  if (!res.ok) throw new Error(t('ui_http_error', await res.text(), res.status));
  return (await res.json()) as HelpRead;
}
