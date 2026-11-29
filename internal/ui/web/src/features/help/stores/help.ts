import { readHelp as readHelpOf, type HelpRead } from '@/features/help/api/help';
import { client } from '@/lib/api-client';
import { createKeptRead, type KeptRead, type KeptState } from '@/lib/kept-read';
import { t } from '@/lib/t';

// The help's lists, read each opening: the help draws what is kept, as it marks nothing of an opening
export type HelpState = KeptState<HelpRead>;
export type HelpLists = KeptRead<HelpRead>;

interface Deps {
  readHelp?: () => Promise<HelpRead>;
}

export const createHelpLists = ({ readHelp = () => readHelpOf(client) }: Deps = {}): HelpLists =>
  createKeptRead(readHelp, (why) => t('ui_help_lists_failed', why));

export const helpLists = createHelpLists();
