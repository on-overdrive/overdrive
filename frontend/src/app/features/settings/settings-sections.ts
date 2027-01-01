import type { IconName } from '@shared/icon/icon';

/** Names a page of the settings. */
export type SettingsSection =
  | 'general'
  | 'appearance'
  | 'notifications'
  | 'keyboardShortcuts'
  | 'agents'
  | 'profiles'
  | 'tokenUsage'
  | 'tokenSavings'
  | 'scripts'
  | 'schedules'
  | 'worktreeHooks'
  | 'gitServer'
  | 'continuousIntegration'
  | 'issues'
  | 'ssh'
  | 'plugins';

/** A page of the settings. */
export interface SectionDefinition {
  identifier: SettingsSection;
  label: string;
  icon: IconName;
  description: string;
  /** Sections with an editor use the whole width. */
  wide?: boolean;
}

/** The pages of the settings, in the groups of the navigation. */
export const SETTINGS_GROUPS: { label: string; sections: SectionDefinition[] }[] = [
  {
    label: 'Overdrive',
    sections: [
      {
        identifier: 'general',
        label: 'General',
        icon: 'settings',
        description: 'Startup and background work',
      },
      {
        identifier: 'appearance',
        label: 'Appearance',
        icon: 'sun',
        description: 'Light, dark, themes, fonts and task cards',
      },
      {
        identifier: 'notifications',
        label: 'Notifications',
        icon: 'bell',
        description: 'When an agent needs you',
      },
      {
        identifier: 'keyboardShortcuts',
        label: 'Keyboard shortcuts',
        icon: 'command',
        description: 'Change a shortcut, or turn it off to leave its keys to the terminals',
      },
    ],
  },
  {
    label: 'Agents',
    sections: [
      {
        identifier: 'agents',
        label: 'Agents',
        icon: 'agent',
        description: 'How each agent starts, and your own agents',
      },
      {
        identifier: 'profiles',
        label: 'Context profiles',
        icon: 'context',
        description: 'Instructions and files added to the brief of a new task',
        wide: true,
      },
      {
        identifier: 'tokenUsage',
        label: 'Token usage',
        icon: 'sparkle',
        description: 'What you did each day, and every token Claude Code used on this computer',
      },
      {
        identifier: 'tokenSavings',
        label: 'Token savings',
        icon: 'gauge',
        description: 'Keep agents from spending tokens for nothing',
      },
    ],
  },
  {
    label: 'Automation',
    sections: [
      {
        identifier: 'scripts',
        label: 'Scripts',
        icon: 'play',
        description: 'Commands one keystroke away, from any workspace',
        wide: true,
      },
      {
        identifier: 'schedules',
        label: 'Scheduled tasks',
        icon: 'clock',
        description: 'Have an agent start on its own, once or on a regular basis',
      },
      {
        identifier: 'worktreeHooks',
        label: 'Worktree hooks',
        icon: 'branch',
        description: 'Scripts run after a worktree is created',
      },
      {
        identifier: 'plugins',
        label: 'Plugins',
        icon: 'sparkle',
        description: 'Themes, agents and profiles from folders',
      },
    ],
  },
  {
    label: 'Integrations',
    sections: [
      {
        identifier: 'gitServer',
        label: 'Source control',
        icon: 'pullRequest',
        description: 'Pull requests and checks of your branches',
      },
      {
        identifier: 'continuousIntegration',
        label: 'Continuous integration',
        icon: 'build',
        description: 'Builds and quality gate of your branches',
      },
      {
        identifier: 'issues',
        label: 'Issues',
        icon: 'kanban',
        description: 'Issues your tasks start from',
      },
      {
        identifier: 'ssh',
        label: 'SSH connections',
        icon: 'terminal',
        description: 'Hosts agents may ask to use',
        wide: true,
      },
    ],
  },
];
export const SETTINGS_SECTIONS = SETTINGS_GROUPS.flatMap((group) => group.sections);
