import {
  Component,
  type ElementRef,
  DestroyRef,
  afterNextRender,
  computed,
  inject,
  signal,
  viewChild,
} from '@angular/core';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { PromptStore } from '@core/dialogs/prompt-store';
import { UnpromptedDialogs } from '@core/dialogs/unprompted-dialogs';
import { PanelsStore } from '@core/workspace/panels-store';
import { IconButton } from '@shared/icon-button/icon-button';
import { AppearanceSettings } from '../appearance-settings/appearance-settings';
import { AgentSettings } from '../agent-settings/agent-settings';
import { ContinuousIntegrationSettings } from '../continuous-integration-settings/continuous-integration-settings';
import { GeneralSettings } from '../general-settings/general-settings';
import { GitServerSettings } from '../git-server-settings/git-server-settings';
import { IssueSettings } from '../issue-settings/issue-settings';
import { KeyboardShortcutSettings } from '../keyboard-shortcut-settings/keyboard-shortcut-settings';
import { NotificationSettings } from '../notification-settings/notification-settings';
import { PluginList } from '../plugin-list/plugin-list';
import { ProfileSettings } from '../profile-settings/profile-settings';
import { ScriptSettings } from '../script-settings/script-settings';
import { ScheduleSettings } from '@features/schedules/schedule-settings/schedule-settings';
import { SettingsNavigation } from '../settings-navigation/settings-navigation';
import { revealSetting } from '../settings-reveal';
import type { SettingsMatch } from '../settings-search';
import { SETTINGS_SECTIONS, type SettingsSection } from '../settings-sections';
import { SSHSettings } from '../ssh-settings/ssh-settings';
import { TokenSavingsSettings } from '../token-savings-settings/token-savings-settings';
import { TokenUsageSettings } from '../token-usage-settings/token-usage-settings';
import { WorktreeHookSettings } from '../worktree-hook-settings/worktree-hook-settings';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The settings, as a page over the whole window under the title bar. */
@Component({
  selector: 'app-settings-dialog',
  imports: [
    TranslatePipe,
    IconButton,
    SettingsNavigation,
    GeneralSettings,
    AppearanceSettings,
    NotificationSettings,
    KeyboardShortcutSettings,
    AgentSettings,
    ProfileSettings,
    ScriptSettings,
    WorktreeHookSettings,
    GitServerSettings,
    ContinuousIntegrationSettings,
    IssueSettings,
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
  protected readonly current = signal<SettingsSection>(
    SETTINGS_SECTIONS.find((section) => section.identifier === this.panels.settingsSection())
      ?.identifier ?? 'general',
  );
  protected readonly section = computed(
    () =>
      SETTINGS_SECTIONS.find((section) => section.identifier === this.current()) ??
      SETTINGS_SECTIONS[0],
  );

  private readonly i18n = inject(I18nStore);
  private readonly body = viewChild.required<ElementRef<HTMLElement>>('body');
  /** Stops looking for the setting picked before. */
  private stopRevealing = (): void => undefined;

  constructor() {
    inject(UnpromptedDialogs).trackOpenDialog();
    inject(DestroyRef).onDestroy(() => this.stopRevealing());
    afterNextRender(() => {
      const label = this.panels.settingsLabel();
      if (label) {
        this.reveal(label);
      }
    });
  }

  /** Opens a page and, when a setting was searched, shows where it is. */
  protected open(match: SettingsMatch): void {
    this.stopRevealing();
    this.current.set(match.section.identifier);
    if (match.label) {
      this.reveal(match.label, match.tab);
    }
  }

  private reveal(label: string, tab?: string): void {
    this.stopRevealing = revealSetting(this.body().nativeElement, this.i18n.t(label), tab);
  }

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
      document.querySelector('app-dialog-frame') ||
      target?.closest('.cm-editor')
    ) {
      return;
    }
    this.close();
  }
}
