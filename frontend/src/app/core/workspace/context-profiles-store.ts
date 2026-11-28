import { Injectable, signal } from '@angular/core';
import type { ContextProfile } from '@backend/domain';
import { Service as ContextsService } from '@backend/features/contexts';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';

const DEFAULT_PROFILE_KEY = 'overdrive.default-profile';

/** The context profiles: built-in, user and plugin ones. */
@Injectable({ providedIn: 'root' })
export class ContextProfilesStore {
  readonly profiles = signal<ContextProfile[]>([]);
  /** The profile a new task starts with; empty for none. */
  readonly defaultIdentifier = signal(readDefault());

  constructor() {
    void this.refresh();
    onRuntimeEvent('plugins:changed', () => void this.refresh());
  }

  async refresh(): Promise<void> {
    if (inDesktopHost()) {
      this.profiles.set((await ContextsService.Profiles()) ?? []);
    }
  }

  /** Saves a user profile and returns it with its identifier. */
  async save(profile: ContextProfile): Promise<ContextProfile> {
    const saved = await ContextsService.SaveProfile(profile);
    await this.refresh();
    return saved;
  }

  async remove(identifier: string): Promise<void> {
    await ContextsService.DeleteProfile(identifier);
    if (this.defaultIdentifier() === identifier) {
      this.setDefault('');
    }
    await this.refresh();
  }

  setDefault(identifier: string): void {
    this.defaultIdentifier.set(identifier);
    try {
      localStorage.setItem(DEFAULT_PROFILE_KEY, identifier);
    } catch {
      // The choice applies to this session only.
    }
  }
}

function readDefault(): string {
  try {
    return localStorage.getItem(DEFAULT_PROFILE_KEY) ?? '';
  } catch {
    return '';
  }
}
