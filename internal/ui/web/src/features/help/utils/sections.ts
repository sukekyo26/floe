import type { MessageKey } from '@/types/messages.gen';
import type { Screen } from '@/types/screen';

export type Section =
  | 'floe'
  | 'pages'
  | 'tasks'
  | 'page'
  | 'settings'
  | 'keys'
  | 'trouble'
  | 'templates'
  | 'parts'
  | 'themes'
  | 'icons'
  | 'own';

// The help's contents: its groups, each with its sections and their names, in the order they are listed
export const CONTENTS: readonly { group: MessageKey; sections: readonly { section: Section; name: MessageKey }[] }[] = [
  {
    group: 'ui_help_group_use',
    sections: [
      { section: 'floe', name: 'ui_help_floe' },
      { section: 'pages', name: 'ui_screen_pages' },
      { section: 'tasks', name: 'ui_screen_tasks' },
      { section: 'page', name: 'ui_help_page' },
      { section: 'settings', name: 'ui_settings' },
      { section: 'keys', name: 'ui_keys' },
      { section: 'trouble', name: 'ui_help_trouble' },
    ],
  },
  {
    group: 'ui_help_group_pages',
    sections: [
      { section: 'templates', name: 'ui_help_templates' },
      { section: 'parts', name: 'ui_help_parts' },
      { section: 'themes', name: 'ui_help_themes' },
      { section: 'icons', name: 'ui_help_icons' },
      { section: 'own', name: 'ui_help_own' },
    ],
  },
];

export const SECTIONS: readonly Section[] = CONTENTS.flatMap((g) => g.sections.map((s) => s.section));

// HelpOpen is what opens the help: the bar's button, on What floe is, or ?, on the shortcuts
export type HelpOpen = 'start' | 'keys';

// openedOn is the section the help opens on
export const openedOn = (by: HelpOpen): Section => (by === 'keys' ? 'keys' : 'floe');

export type KeyGroup = 'list' | 'tasks' | 'frame';

// keyGroups are the shortcuts' groups, the screen's first
export function keyGroups(screen: Screen): KeyGroup[] {
  const now: KeyGroup =
    screen === 'taskList' || screen === 'taskPage' ? 'tasks' : screen === 'frame' ? 'frame' : 'list';
  return [now, ...(['list', 'tasks', 'frame'] as const).filter((g) => g !== now)];
}
