import { Injectable, inject, signal } from '@angular/core';
import { Service as TerminalService, type Shell } from '@backend/features/terminals';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { readFailure } from '@core/runtime/failure';

/** The shells installed on this computer, found once. */
@Injectable({ providedIn: 'root' })
export class ShellsStore {
  readonly shells = signal<Shell[]>([]);
  private readonly toasts = inject(ToastStore);
  private loading?: Promise<void>;

  load(): Promise<void> {
    this.loading ??= this.fetch();
    return this.loading;
  }

  /** Opens a PowerShell of an administrator in its own window; Windows asks the user first. */
  async openAsAdministrator(workingDirectory: string): Promise<void> {
    try {
      await TerminalService.OpenAsAdministrator(workingDirectory);
    } catch (error) {
      // The user changed their mind.
      if (readFailure(error).kind !== 'denied') {
        this.toasts.showFailure(error);
      }
    }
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
