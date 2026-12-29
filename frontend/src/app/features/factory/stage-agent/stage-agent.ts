import { Component, computed, inject, input, output, signal } from '@angular/core';
import { Service as AgentsService, type Catalog } from '@backend/features/agents';
import type { AgentChoice, Stage } from '@backend/features/workflows';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { AgentsStore } from '@core/workspace/agents-store';
import { Combobox } from '@shared/combobox/combobox';
import { modelOptions } from '@shared/combobox/model-options';
import { EFFORT_LABELS } from '@shared/effort-labels';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu/select-menu';
import { AGENT_OF_THE_TASK } from '../workflow-templates';

/** What an agent chosen for a stage lets the user set. */
const AGENT_SETTINGS = ['Model', 'Effort', 'Mode'];

/** The agent that works in a stage, with its model, effort and mode. */
@Component({
  selector: 'app-stage-agent',
  imports: [TranslatePipe, Combobox, SelectMenu],
  templateUrl: './stage-agent.html',
  styleUrl: './stage-agent.css',
})
export class StageAgent {
  private readonly agents = inject(AgentsStore);
  private readonly i18n = inject(I18nStore);
  readonly stage = input.required<Stage>();
  readonly changed = output<AgentChoice>();

  private readonly catalogs = signal<Record<string, Catalog | undefined>>({});
  protected readonly settings = AGENT_SETTINGS;
  protected readonly choice = computed(() => this.stage().agent);
  /** The only choice of a setting while the stage keeps the agent of the task. */
  protected readonly asTheTask = computed<SelectMenuOption<string>[]>(() => [
    { value: '', label: this.i18n.t('As the task') },
  ]);
  protected readonly catalog = computed(() => this.catalogs()[this.choice().providerIdentifier]);
  protected readonly providers = computed<SelectMenuOption<string>[]>(() => {
    const chosen = this.choice().providerIdentifier;
    const identifiers = this.agents
      .usable()
      .filter((provider) => provider.supportsPrompt)
      .map((provider) => provider.identifier);
    // One removed or turned off since still shows, to be changed.
    const listed = !chosen || identifiers.includes(chosen) ? identifiers : [...identifiers, chosen];
    return [
      { value: '', label: this.i18n.t('The agent of the task') },
      ...listed.map((value) => ({ value, label: this.agents.displayName(value) })),
    ];
  });
  protected readonly models = computed(() => modelOptions(this.catalog()?.models));
  protected readonly efforts = computed<SelectMenuOption<string>[]>(() => [
    { value: '', label: this.i18n.t('Default effort') },
    ...(this.catalog()?.efforts ?? []).map((value) => ({
      value,
      label: this.i18n.t(EFFORT_LABELS[value] ?? value),
    })),
  ]);
  protected readonly modes = computed<SelectMenuOption<string>[]>(() => [
    { value: '', label: this.i18n.t('Default mode') },
    ...(this.catalog()?.modes ?? []).map((mode) => ({
      value: mode.identifier,
      label: this.i18n.t(mode.label),
    })),
  ]);
  protected readonly mode = computed(() =>
    this.catalog()?.modes?.find((mode) => mode.identifier === this.choice().mode),
  );

  constructor() {
    if (inDesktopHost()) {
      void AgentsService.Catalogs().then((catalogs) => this.catalogs.set(catalogs ?? {}));
    }
  }

  /** The model, the effort and the mode of an agent mean nothing to another. */
  protected changeProvider(providerIdentifier: string): void {
    this.changed.emit({ ...AGENT_OF_THE_TASK, providerIdentifier });
  }

  protected change(changes: Partial<AgentChoice>): void {
    this.changed.emit({ ...this.choice(), ...changes });
  }
}
