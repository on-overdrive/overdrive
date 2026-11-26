import { Injectable, signal } from '@angular/core';
import type { ContextProfile } from '@backend/domain';
import { Service as ContextsService } from '@backend/features/contexts';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';

/** The context profiles: built-in, user and plugin ones. */
@Injectable({ providedIn: 'root' })
export class ContextProfilesStore {
  readonly profiles = signal<ContextProfile[]>([]);

  constructor() {
    void this.refresh();
    onRuntimeEvent('plugins:changed', () => void this.refresh());
  }

  async refresh(): Promise<void> {
    if (inDesktopHost()) {
      this.profiles.set((await ContextsService.Profiles()) ?? []);
    }
  }

  async save(profile: ContextProfile): Promise<void> {
    await ContextsService.SaveProfile(profile);
    await this.refresh();
  }

  async remove(identifier: string): Promise<void> {
    await ContextsService.DeleteProfile(identifier);
    await this.refresh();
  }
}
