import { Component, computed, inject, signal } from '@angular/core';
import { Service as AgentsService, type Catalog } from '@backend/features/agents';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { AgentsStore } from '@core/workspace/agents-store';
import { ContextProfilesStore } from '@core/workspace/context-profiles-store';
import { Combobox, type ComboboxOption } from '@shared/combobox';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu';
import { BotSettingsDraft } from './bot-settings-draft';

/** The agent of a bot, its model and effort, and its context profile. */
@Component({
  selector: 'app-bot-agent-section',
  imports: [TranslatePipe, Combobox, SelectMenu],
  template: `
    <h3 class="card-title">{{ 'Agent' | t }}</h3>
    <div class="card">
      <div class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Agent' | t }}</span>
          <span class="row-hint">{{ 'The program the bot runs on' | t }}</span>
        </span>
        <app-select-menu
          class="row-control"
          [label]="'Agent' | t"
          [options]="agentOptions()"
          [value]="draft.agent()"
          (valueChange)="draft.agent.set($event)"
        />
      </div>
      @if (catalog()?.modelFlag) {
        <div class="row">
          <span class="row-text">
            <span class="row-label">{{ 'Model' | t }}</span>
            <span class="row-hint">{{
              'Empty keeps the model chosen for bots in the settings of the agent' | t
            }}</span>
          </span>
          <app-combobox
            class="row-control"
            label="Model"
            placeholder="The default of the agent"
            [monospace]="true"
            [options]="models()"
            [value]="draft.capabilities().model"
            (valueChange)="draft.change({ model: $event })"
          />
        </div>
      }
      @if (efforts().length > 1) {
        <div class="row">
          <span class="row-text">
            <span class="row-label">{{ 'Effort' | t }}</span>
            <span class="row-hint">{{ 'How much the model thinks before it answers' | t }}</span>
          </span>
          <app-select-menu
            class="row-control"
            [label]="'Effort' | t"
            [options]="efforts()"
            [value]="draft.capabilities().effort"
            (valueChange)="draft.change({ effort: $event })"
          />
        </div>
      }
    </div>

    <h3 class="card-title second">{{ 'Context' | t }}</h3>
    <div class="card">
      <div class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Context profile' | t }}</span>
          <span class="row-hint">{{
            'Instructions and files to read first, added to what the bot reads at the start of each conversation'
              | t
          }}</span>
        </span>
        <app-select-menu
          class="row-control"
          [label]="'Context profile' | t"
          [options]="profileOptions()"
          [value]="draft.capabilities().profileIdentifier"
          (valueChange)="draft.change({ profileIdentifier: $event })"
        />
      </div>
    </div>
  `,
  styleUrl: './bot-settings-card.css',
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
