import { Component, computed, inject, signal } from '@angular/core';
import { Service as AgentsService, type Catalog } from '@backend/features/agents';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { AgentsStore } from '@core/workspace/agents-store';
import { ContextProfilesStore } from '@core/workspace/context-profiles-store';
import { Combobox, type ComboboxOption } from '@shared/combobox/combobox';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu/select-menu';
import { BotSettingsDraft } from '../bot-settings-draft';

/** The agent of a bot, its model and effort, and its context profile. */
@Component({
  selector: 'app-bot-agent-section',
  imports: [TranslatePipe, Combobox, SelectMenu],
  templateUrl: './bot-agent-section.html',
  styleUrl: '../bot-settings-card.css',
  styles: `
    .second {
      margin-top: var(--space-7);
    }
  `,
})
export class BotAgentSection {
  protected readonly draft = inject(BotSettingsDraft);
  private readonly agents = inject(AgentsStore);
  private readonly profiles = inject(ContextProfilesStore);
  private readonly i18n = inject(I18nStore);
  private readonly catalogs = signal<Record<string, Catalog | undefined>>({});

  protected readonly catalog = computed(() => this.catalogs()[this.draft.agent()]);

  /** The usable agents, and the one of the bot even when turned off since. */
  protected readonly agentOptions = computed<SelectMenuOption<string>[]>(() =>
    this.agents
      .installed()
      .filter((agent) => !agent.disabled || agent.identifier === this.draft.agent())
      .map((agent) => ({ value: agent.identifier, label: agent.displayName })),
  );
  protected readonly models = computed<ComboboxOption[]>(() =>
    (this.catalog()?.models ?? []).map((value) => ({ value })),
  );
  protected readonly efforts = computed<SelectMenuOption<string>[]>(() => [
    { value: '', label: this.i18n.t('Default effort') },
    ...(this.catalog()?.efforts ?? []).map((value) => ({ value, label: value })),
  ]);
  protected readonly profileOptions = computed<SelectMenuOption<string>[]>(() => [
    { value: '', label: this.i18n.t('None') },
    ...this.profiles
      .profiles()
      .map((profile) => ({ value: profile.identifier, label: profile.name })),
  ]);

  constructor() {
    if (inDesktopHost()) {
      void AgentsService.Catalogs().then((catalogs) => this.catalogs.set(catalogs ?? {}));
    }
  }
}
