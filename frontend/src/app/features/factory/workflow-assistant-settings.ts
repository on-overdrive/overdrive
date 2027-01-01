import { computed, inject, Injectable, signal } from '@angular/core';
import { Service as AgentsService, type Catalog, type Options } from '@backend/features/agents';
import { AgentsStore } from '@core/workspace/agents-store';

const STORAGE_KEY = 'overdrive.factory-assistant';

/** Whether a change applies at once, or waits for the user to agree. */
export type AssistantMode = 'auto' | 'plan';

interface Choices {
  mode: AssistantMode;
  /** By agent; one missing or empty is what the agent is set to. */
  models: Record<string, string>;
  efforts: Record<string, string>;
}

/** The model, the effort and the mode of the agent that changes workflows, kept on this computer. */
@Injectable({ providedIn: 'root' })
export class WorkflowAssistantSettings {
  private readonly agents = inject(AgentsStore);
  private readonly catalogs = signal<Record<string, Catalog | undefined>>({});
  private readonly options = signal<Record<string, Options | undefined>>({});
  private readonly choices = signal(readChoices());

  readonly provider = computed(() => this.agents.defaultProvider());
  readonly models = computed(() => this.catalogs()[this.provider()]?.models ?? []);
  readonly efforts = computed(() => this.catalogs()[this.provider()]?.efforts ?? []);
  /** The model the settings of the agent name, if any. */
  readonly defaultModel = computed(() => this.options()[this.provider()]?.model ?? '');
  readonly model = computed(() => this.choices().models[this.provider()] ?? '');
  readonly effort = computed(() => this.choices().efforts[this.provider()] ?? '');
  readonly mode = computed(() => this.choices().mode);

  /** Reads what the agents offer, and what their settings became. */
  async load(): Promise<void> {
    const [catalogs, options] = await Promise.all([
      AgentsService.Catalogs(),
      AgentsService.Options(),
    ]);
    this.catalogs.set(catalogs ?? {});
    this.options.set(options ?? {});
  }

  chooseModel(model: string): void {
    this.keep({ models: { ...this.choices().models, [this.provider()]: model } });
  }

  chooseEffort(effort: string): void {
    this.keep({ efforts: { ...this.choices().efforts, [this.provider()]: effort } });
  }

  chooseMode(mode: AssistantMode): void {
    this.keep({ mode });
  }

  private keep(changed: Partial<Choices>): void {
    this.choices.update((choices) => ({ ...choices, ...changed }));
    try {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(this.choices()));
    } catch {
      // Without storage, the choice lasts until the window closes.
    }
  }
}

function readChoices(): Choices {
  let stored: Partial<Choices> | null = null;
  try {
    stored = JSON.parse(localStorage.getItem(STORAGE_KEY) ?? 'null') as Partial<Choices> | null;
  } catch {
    // Nothing usable was kept.
  }
  return {
    mode: stored?.mode === 'plan' ? 'plan' : 'auto',
    models: stored?.models ?? {},
    efforts: stored?.efforts ?? {},
  };
}
