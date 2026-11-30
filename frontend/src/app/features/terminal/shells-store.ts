import { Injectable, signal } from '@angular/core';
import { Service as TerminalService, type Shell } from '@backend/features/terminals';
import { inDesktopHost } from '@core/runtime/desktop-host';

/** The shells installed on this computer, found once. */
@Injectable({ providedIn: 'root' })
export class ShellsStore {
  readonly shells = signal<Shell[]>([]);
  private loading?: Promise<void>;

  load(): Promise<void> {
    this.loading ??= this.fetch();
    return this.loading;
  }

  private async fetch(): Promise<void> {
    if (!inDesktopHost()) {
      return;
    }
    try {
      this.shells.set((await TerminalService.Shells()) ?? []);
    } catch {
      // The menu offers the default shell only.
    }
  }
}
