import { computed, Injectable, signal } from '@angular/core';
import { Service as AgentsService, type Available } from '@backend/features/agents';
import { inDesktopHost } from '@core/runtime/desktop-host';

const DEFAULT_PROVIDER_STORAGE_KEY = 'gouvern-ai.default-provider';

/** The agents a task can use, with whether they are installed. */
@Injectable({ providedIn: 'root' })
export class AgentsStore {
  readonly providers = signal<Available[]>([]);
  readonly installed = computed(() => this.providers().filter((provider) => provider.installed));

  constructor() {
    void this.refresh();
  }

  async refresh(): Promise<void> {
    if (inDesktopHost()) {
      this.providers.set((await AgentsService.Providers()) ?? []);
    }
  }

  displayName(identifier: string): string {
    return (
      this.providers().find((provider) => provider.identifier === identifier)?.displayName ??
      identifier
    );
  }

  /** The agent picked last time, or the first installed one. */
  defaultProvider(): string {
    let remembered = '';
    try {
      remembered = localStorage.getItem(DEFAULT_PROVIDER_STORAGE_KEY) ?? '';
    } catch {
      // No remembered choice.
    }
    if (this.installed().some((provider) => provider.identifier === remembered)) {
      return remembered;
    }
    return this.installed()[0]?.identifier ?? this.providers()[0]?.identifier ?? '';
  }

  rememberDefault(identifier: string): void {
    try {
      localStorage.setItem(DEFAULT_PROVIDER_STORAGE_KEY, identifier);
    } catch {
      // The choice applies to this session only.
    }
  }
}
