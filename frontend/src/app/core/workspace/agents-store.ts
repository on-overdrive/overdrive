import { computed, Injectable, signal } from '@angular/core';
import { Service as AgentsService, type Available } from '@backend/features/agents';
import { inDesktopHost } from '@core/runtime/desktop-host';

const DEFAULT_PROVIDER_STORAGE_KEY = 'overdrive.default-provider';

/** The agents a task can use, with whether they are installed. */
@Injectable({ providedIn: 'root' })
export class AgentsStore {
  readonly providers = signal<Available[]>([]);
  readonly installed = computed(() => this.providers().filter((provider) => provider.installed));
  /**
   * The agents new work can start with: installed and not turned off. With
   * only one, the screens that start an agent skip the choice.
   */
  readonly usable = computed(() => this.installed().filter((provider) => !provider.disabled));
  /** The agent chosen in the settings for new tasks; empty keeps the last used. */
  readonly chosenDefault = signal('');
  /** Whether clicking the branch of a project starts an agent when none runs there. */
  readonly startsOnBranch = signal(false);

  constructor() {
    void this.refresh();
  }

  async refresh(): Promise<void> {
    if (inDesktopHost()) {
      const [providers, chosen, startsOnBranch] = await Promise.all([
        AgentsService.Providers(),
        AgentsService.DefaultAgent(),
        AgentsService.StartAgentOnBranch(),
      ]);
      this.providers.set(providers ?? []);
      this.chosenDefault.set(chosen);
      this.startsOnBranch.set(startsOnBranch);
    }
  }

  /** Makes an agent the one new tasks start with; empty goes back to the last used. */
  async chooseDefault(identifier: string): Promise<void> {
    const previous = this.chosenDefault();
    this.chosenDefault.set(identifier);
    try {
      await AgentsService.SetDefaultAgent(identifier);
    } catch (error) {
      this.chosenDefault.set(previous);
      throw error;
    }
  }

  async changeStartsOnBranch(enabled: boolean): Promise<void> {
    const previous = this.startsOnBranch();
    this.startsOnBranch.set(enabled);
    try {
      await AgentsService.SetStartAgentOnBranch(enabled);
    } catch (error) {
      this.startsOnBranch.set(previous);
      throw error;
    }
  }

  /** Turns an agent on or off; off, it is kept but no longer offered. */
  async setEnabled(identifier: string, enabled: boolean): Promise<void> {
    const previous = this.providers();
    this.providers.update((providers) =>
      providers.map((provider) =>
        provider.identifier === identifier ? { ...provider, disabled: !enabled } : provider,
      ),
    );
    try {
      await AgentsService.SetAgentEnabled(identifier, enabled);
    } catch (error) {
      this.providers.set(previous);
      throw error;
    }
  }

  displayName(identifier: string): string {
    return (
      this.providers().find((provider) => provider.identifier === identifier)?.displayName ??
      identifier
    );
  }

  /** The agent chosen in the settings, else the one picked last time, else the first usable. */
  defaultProvider(): string {
    const chosen = this.chosenDefault();
    if (this.usable().some((provider) => provider.identifier === chosen)) {
      return chosen;
    }
    let remembered = '';
    try {
      remembered = localStorage.getItem(DEFAULT_PROVIDER_STORAGE_KEY) ?? '';
    } catch {
      // No remembered choice.
    }
    if (this.usable().some((provider) => provider.identifier === remembered)) {
      return remembered;
    }
    return (
      this.usable()[0]?.identifier ??
      this.installed()[0]?.identifier ??
      this.providers()[0]?.identifier ??
      ''
    );
  }

  rememberDefault(identifier: string): void {
    try {
      localStorage.setItem(DEFAULT_PROVIDER_STORAGE_KEY, identifier);
    } catch {
      // The choice applies to this session only.
    }
  }
}
