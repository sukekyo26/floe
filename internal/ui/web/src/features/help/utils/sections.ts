import type { MessageKey } from '@/types/messages.gen';
import type { Screen } from '@/types/screen';

export type Section =
  | 'floe'
  | 'pages'
  | 'tasks'
  | 'page'
  | 'templates'
  | 'parts'
  | 'themes'
  | 'own'
  | 'keys'
  | 'version';

// The help's contents: its groups, each with its sections and their names, in the order they are listed
export const CONTENTS: readonly { group: MessageKey; sections: readonly { section: Section; name: MessageKey }[] }[] = [
  { group: 'ui_help_group_start', sections: [{ section: 'floe', name: 'ui_help_floe' }] },
  {
    group: 'ui_help_group_screens',
    sections: [
      { section: 'pages', name: 'ui_screen_pages' },
      { section: 'tasks', name: 'ui_screen_tasks' },
      { section: 'page', name: 'ui_help_page' },
    ],
  },
  {
    group: 'ui_help_group_make',
    sections: [
      { section: 'templates', name: 'ui_help_templates' },
      { section: 'parts', name: 'ui_help_parts' },
      { section: 'themes', name: 'ui_help_themes' },
      { section: 'own', name: 'ui_help_own' },
    ],
  },
  {
    group: 'ui_help_group_more',
    sections: [
      { section: 'keys', name: 'ui_keys' },
      { section: 'version', name: 'ui_help_version' },
    ],
  },
];

export const SECTIONS: readonly Section[] = CONTENTS.flatMap((g) => g.sections.map((s) => s.section));

// HelpOpen is what opens the help: the bar's button, on the screen's section, or ?, on the shortcuts
export type HelpOpen = 'screen' | 'keys';

// openedOn is the section the help opens on from screen: its screen's, or the shortcuts
export function openedOn(screen: Screen, by: HelpOpen): Section {
  if (by === 'keys') return 'keys';
  if (screen === 'taskList' || screen === 'taskPage') return 'tasks';
  return screen === 'frame' ? 'page' : 'pages';
}

export type KeyGroup = 'list' | 'tasks' | 'frame';

// keyGroups are the shortcuts' groups, the screen's first
export function keyGroups(screen: Screen): KeyGroup[] {
  const now: KeyGroup =
    screen === 'taskList' || screen === 'taskPage' ? 'tasks' : screen === 'frame' ? 'frame' : 'list';
  return [now, ...(['list', 'tasks', 'frame'] as const).filter((g) => g !== now)];
}
