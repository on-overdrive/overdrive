import { Component, computed, inject, signal } from '@angular/core';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { PromptStore } from '@core/dialogs/prompt-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { Icon, type IconName } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { KeyboardHint } from '@shared/keyboard-hint';
import { AppearanceSettings } from './appearance-settings';
import { AgentSettings } from './agent-settings';
import { GeneralSettings } from './general-settings';
import { GitServerSettings } from './git-server-settings';
import { JenkinsSettings } from './jenkins-settings';
import { JiraSettings } from './jira-settings';
import { LinearSettings } from './linear-settings';
import { NotificationSettings } from './notification-settings';
import { PluginList } from './plugin-list';
import { ProfileSettings } from './profile-settings';
import { ScriptSettings } from './script-settings';
import { ScheduleSettings } from '@features/schedules/schedule-settings';
import { SSHSettings } from './ssh-settings';
import { TokenSavingsSettings } from './token-savings-settings';
import { TokenUsageSettings } from './token-usage-settings';
import { WorktreeHookSettings } from './worktree-hook-settings';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

type SettingsSection =
  | 'general'
  | 'appearance'
  | 'notifications'
  | 'agents'
  | 'profiles'
  | 'tokenUsage'
  | 'tokenSavings'
  | 'scripts'
  | 'schedules'
  | 'worktreeHooks'
  | 'jira'
  | 'linear'
  | 'gitServer'
  | 'jenkins'
  | 'ssh'
  | 'plugins';

interface SectionDefinition {
  identifier: SettingsSection;
  label: string;
  icon: IconName;
  description: string;
  /** Sections with an editor use the whole width. */
  wide?: boolean;
}

const GROUPS: { label: string; sections: SectionDefinition[] }[] = [
  {
    label: 'Overdrive',
    sections: [
      {
        identifier: 'general',
        label: 'General',
        icon: 'settings',
        description: 'Startup and background work.',
      },
      {
        identifier: 'appearance',
        label: 'Appearance',
        icon: 'sun',
        description: 'Light, dark and themes.',
      },
      {
        identifier: 'notifications',
        label: 'Notifications',
        icon: 'bell',
        description: 'When an agent needs you.',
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
        description: 'How each agent starts, and your own agents.',
      },
      {
        identifier: 'profiles',
        label: 'Context profiles',
        icon: 'context',
        description: 'Instructions and files added to the brief of a new task.',
        wide: true,
      },
      {
        identifier: 'tokenUsage',
        label: 'Token usage',
        icon: 'sparkle',
        description: 'Every token Claude Code used on this computer.',
      },
      {
        identifier: 'tokenSavings',
        label: 'Token savings',
        icon: 'gauge',
        description: 'Keep agents from spending tokens for nothing.',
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
        description: 'Commands one keystroke away, from any workspace.',
        wide: true,
      },
      {
        identifier: 'schedules',
        label: 'Scheduled tasks',
        icon: 'clock',
        description: 'Have an agent start on its own, once or on a regular basis.',
      },
      {
        identifier: 'worktreeHooks',
        label: 'Worktree hooks',
        icon: 'branch',
        description: 'Scripts run after a worktree is created.',
      },
      {
        identifier: 'plugins',
        label: 'Plugins',
        icon: 'sparkle',
        description: 'Themes, agents and profiles from folders.',
      },
    ],
  },
  {
    label: 'Integrations',
    sections: [
      {
        identifier: 'jira',
        label: 'Jira',
        icon: 'kanban',
        description: 'Issues your tasks start from.',
      },
      {
        identifier: 'linear',
        label: 'Linear',
        icon: 'kanban',
        description: 'Linear issues your tasks start from.',
      },
      {
        identifier: 'gitServer',
        label: 'Git server',
        icon: 'pullRequest',
        description: 'Pull requests and checks of your branches.',
      },
      {
        identifier: 'jenkins',
        label: 'Jenkins',
        icon: 'build',
        description: 'Builds of your branches.',
      },
      {
        identifier: 'ssh',
        label: 'SSH connections',
        icon: 'terminal',
        description: 'Hosts agents may ask to use.',
        wide: true,
      },
    ],
  },
];
const SECTIONS = GROUPS.flatMap((group) => group.sections);

/** The settings, as a page over the whole window under the title bar. */
@Component({
  selector: 'app-settings-dialog',
  imports: [
    TranslatePipe,
    Icon,
    IconButton,
    KeyboardHint,
    GeneralSettings,
    AppearanceSettings,
    NotificationSettings,
    AgentSettings,
    ProfileSettings,
    ScriptSettings,
    WorktreeHookSettings,
    JiraSettings,
    LinearSettings,
    GitServerSettings,
    JenkinsSettings,
    SSHSettings,
    PluginList,
    TokenUsageSettings,
    TokenSavingsSettings,
    ScheduleSettings,
  ],
  host: { '(document:keydown.escape)': 'closeOnEscape($event)' },
  templateUrl: './settings-dialog.html',
  styleUrl: './settings-dialog.css',
})
export class SettingsDialog {
  protected readonly panels = inject(PanelsStore);
  private readonly confirmations = inject(ConfirmationStore);
  private readonly prompts = inject(PromptStore);
  protected readonly groups = GROUPS;
  protected readonly current = signal<SettingsSection>(
    SECTIONS.find((section) => section.identifier === this.panels.settingsSection())?.identifier ??
      'general',
  );
  protected readonly section = computed(
    () => SECTIONS.find((section) => section.identifier === this.current()) ?? SECTIONS[0],
  );

  protected close(): void {
    this.panels.settingsOpen.set(false);
  }

  /** Escape closes the page, unless a menu, a dialog or the code editor uses it. */
  protected closeOnEscape(event: Event): void {
    const target = event.target as HTMLElement | null;
    if (
      event.defaultPrevented ||
      this.confirmations.pending() ||
      this.prompts.pending() ||
      target?.closest('.cm-editor')
    ) {
      return;
    }
    this.close();
  }
}
