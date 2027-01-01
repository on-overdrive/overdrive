import { Injectable, signal } from '@angular/core';
import { Service as AgentsService } from '@backend/features/agents';
import { inDesktopHost } from '@core/runtime/desktop-host';

/** The agents whose Sandbox setting is on; without it, none runs in a sandbox. */
@Injectable({ providedIn: 'root' })
export class SandboxSettingStore {
  private readonly enabled = signal<ReadonlySet<string>>(new Set());

  constructor() {
    if (!inDesktopHost()) {
      return;
    }
    void AgentsService.Options().then((options) => {
      for (const [provider, choices] of Object.entries(options ?? {})) {
        this.record(provider, choices?.sandboxed ?? false);
      }
    });
  }

  isEnabled(provider: string): boolean {
    return this.enabled().has(provider);
  }

  /** Follows the setting once it is saved. */
  record(provider: string, sandboxed: boolean): void {
    this.enabled.update((providers) => {
      const next = new Set(providers);
      if (sandboxed) {
        next.add(provider);
      } else {
        next.delete(provider);
      }
      return next;
    });
  }
}
