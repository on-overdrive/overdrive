import { BotsStore } from '@core/workspace/bots-store';
import { Component, computed, inject, signal } from '@angular/core';
import { Service as TasksService } from '@backend/features/tasks';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { FactoryExperiment } from '@core/workspace/factory-experiment';
import { UsageStore } from '@core/workspace/usage-store';
import { FetchStore } from '@core/workspace/fetch-store';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { I18nStore, type LanguageChoice } from '@shared/i18n/i18n-store';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control/segmented-control';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ChatPreferenceStore } from '@features/chat/chat-preference-store';
import { JumpBackInStore } from '@features/jump-back-in/jump-back-in-store';
import { DictationSettingsCard } from '../dictation-settings-card/dictation-settings-card';
import { UpdateSettingsCard } from '../update-settings-card/update-settings-card';
import { StaleBranchesSettingsCard } from '../stale-branches-settings-card/stale-branches-settings-card';

/** The languages of the interface, each named in itself. */
const LANGUAGES: SegmentOption<LanguageChoice>[] = [
  { value: 'system', label: 'Auto' },
  { value: 'en', label: 'English' },
  { value: 'fr', label: 'Français' },
  { value: 'es', label: 'Español' },
  { value: 'zh', label: '中文' },
  { value: 'ar', label: 'العربية' },
];

/** Minutes between two fetches of the remotes; zero never fetches. */
const FETCH_INTERVALS: SegmentOption<string>[] = [
  { value: '0', label: 'Never' },
  { value: '1', label: '1 min' },
  { value: '5', label: '5 min' },
  { value: '15', label: '15 min' },
  { value: '60', label: '1 hour' },
];

/** Preferences of the whole application, such as resuming agents on launch. */
@Component({
  selector: 'app-general-settings',
  imports: [
    TranslatePipe,
    SegmentedControl,
    DictationSettingsCard,
    UpdateSettingsCard,
    StaleBranchesSettingsCard,
  ],
  templateUrl: './general-settings.html',
  styleUrls: ['../settings-section.css', '../settings-card.css'],
  styles: `
    .experimental {
      margin-left: var(--space-2);
      padding: 0 var(--space-3);
      border-radius: var(--radius-sm);
      background: var(--color-accent-soft);
      color: var(--color-accent);
      font-size: var(--text-xs);
      font-weight: 600;
    }
  `,
})
export class GeneralSettings {
  protected readonly chat = inject(ChatPreferenceStore);
  protected readonly bots = inject(BotsStore);
  protected readonly factory = inject(FactoryExperiment);
  protected readonly jumpBackIn = inject(JumpBackInStore);
  private readonly fetches = inject(FetchStore);
  protected readonly i18n = inject(I18nStore);
  private readonly confirmations = inject(ConfirmationStore);
  protected readonly usage = inject(UsageStore);
  protected readonly languages = LANGUAGES;
  protected readonly autoResume = signal(false);
  protected readonly linkedTasks = signal(true);
  protected readonly fetchIntervals = FETCH_INTERVALS;
  protected readonly fetchInterval = computed(() => String(this.fetches.intervalMinutes()));

  /** Hides the tool calls once the user read what they would miss. */
  protected async changeToolsHidden(toggle: HTMLInputElement): Promise<void> {
    if (!toggle.checked) {
      this.chat.setToolsHidden(false);
      return;
    }
    const confirmed = await this.confirmations.ask({
      title: this.i18n.t('Hide the tool calls?'),
      message: this.i18n.t(
        'You will no longer see the commands the agents run nor the files they read and change, only what they tell you. An agent can then do something you did not expect without you noticing: check its work in the review before you push it.',
      ),
      confirmLabel: 'Hide them',
      tone: 'danger',
    });
    toggle.checked = confirmed;
    this.chat.setToolsHidden(confirmed);
  }

  constructor() {
    if (inDesktopHost()) {
      void TasksService.AutoResume().then((enabled) => this.autoResume.set(enabled));
      void TasksService.LinkedTasks().then((enabled) => this.linkedTasks.set(enabled));
    }
  }

  protected async changeAutoResume(enabled: boolean): Promise<void> {
    this.autoResume.set(enabled);
    if (inDesktopHost()) {
      await TasksService.SetAutoResume(enabled);
    }
  }

  protected async changeLinkedTasks(enabled: boolean): Promise<void> {
    this.linkedTasks.set(enabled);
    if (inDesktopHost()) {
      await TasksService.SetLinkedTasks(enabled);
    }
  }

  protected changeFetchInterval(minutes: string): void {
    if (inDesktopHost()) {
      void this.fetches.changeInterval(Number(minutes));
    }
  }
}
