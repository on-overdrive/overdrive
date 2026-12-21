import { Component, computed, inject, input, model, signal } from '@angular/core';
import type { AgentWork } from '@backend/domain';
import {
  Service as AgentsService,
  type Catalog,
  type Options,
  type WorkOptions,
} from '@backend/features/agents';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { Combobox, type ComboboxOption } from '@shared/combobox/combobox';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu/select-menu';

/** The model and effort an agent takes for a kind of work when none is chosen. */
export function defaultChoice(options: Options | undefined, work: AgentWork): WorkOptions {
  const own = options?.work?.[work];
  return { model: own?.model || options?.model || '', effort: own?.effort ?? '' };
}

/**
 * Chooses the model and effort of one agent about to start, over those of the
 * settings, shown as the default. Nothing shows for an agent that has neither.
 */
@Component({
  selector: 'app-model-choice-picker',
  imports: [TranslatePipe, Combobox, SelectMenu],
  templateUrl: './model-choice-picker.html',
  styleUrl: './model-choice-picker.css',
})
export class ModelChoicePicker {
  private readonly i18n = inject(I18nStore);
  readonly providerIdentifier = input.required<string>();
  readonly work = input.required<AgentWork>();
  readonly choice = model.required<WorkOptions>();

  private readonly catalogs = signal<Record<string, Catalog | undefined>>({});
  private readonly options = signal<Record<string, Options | undefined>>({});
  protected readonly catalog = computed(() => this.catalogs()[this.providerIdentifier()]);
  protected readonly defaults = computed(() =>
    defaultChoice(this.options()[this.providerIdentifier()], this.work()),
  );
  protected readonly models = computed<ComboboxOption[]>(() =>
    (this.catalog()?.models ?? []).map((value) => ({ value })),
  );
  protected readonly efforts = computed<SelectMenuOption<string>[]>(() => {
    const standard = this.i18n.t('Default effort');
    const { effort } = this.defaults();
    return [
      { value: '', label: effort ? `${standard} (${effort})` : standard },
      ...(this.catalog()?.efforts ?? []).map((value) => ({ value, label: value })),
    ];
  });

  constructor() {
    if (inDesktopHost()) {
      void AgentsService.Catalogs().then((catalogs) => this.catalogs.set(catalogs ?? {}));
      void AgentsService.Options().then((options) => this.options.set(options ?? {}));
    }
  }

  protected change(change: Partial<WorkOptions>): void {
    this.choice.update((choice) => ({ ...choice, ...change }));
  }
}
