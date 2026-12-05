import type { MessageKey } from '@/types/messages.gen';

export type SettingPart = 'theme' | 'answers' | 'mode';

// SETTING_GROUPS is the settings in the order the settings' list and the help tell them: each group's heading and its
// parts, with their name, what they are, and more the help says
export const SETTING_GROUPS: readonly {
  readonly title: MessageKey;
  readonly parts: readonly { part: SettingPart; title: MessageKey; about: MessageKey; more: MessageKey }[];
}[] = [
  {
    title: 'ui_settings_group_theme',
    parts: [
      { part: 'theme', title: 'ui_settings_theme', about: 'ui_settings_theme_about', more: 'ui_help_theme_text' },
    ],
  },
  {
    title: 'ui_settings_group_page',
    parts: [
      { part: 'answers', title: 'ui_wait_answers', about: 'ui_wait_answers_about', more: 'ui_wait_answers_more' },
    ],
  },
  {
    title: 'ui_settings_group_task',
    parts: [{ part: 'mode', title: 'ui_task_mode', about: 'ui_task_mode_about', more: 'ui_task_mode_more' }],
  },
];
