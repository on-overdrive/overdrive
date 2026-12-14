import { Injectable, signal } from '@angular/core';
import { Service as PortsService, type Listener } from '@backend/features/ports';
import { inDesktopHost } from '@core/runtime/desktop-host';

/** The processes listening on a TCP port, read when the dialog opens or asks again. */
@Injectable({ providedIn: 'root' })
export class PortsStore {
  readonly listeners = signal<Listener[]>([]);
  readonly loading = signal(false);

  async refresh(): Promise<void> {
    if (!inDesktopHost()) {
      return;
    }
    this.loading.set(true);
    try {
      this.listeners.set((await PortsService.Listeners()) ?? []);
    } finally {
      this.loading.set(false);
    }
  }

  async stop(listener: Listener): Promise<void> {
    await PortsService.Stop(listener.processId);
    await this.refresh();
  }

  /** Stops a process overdrive has no right to, which Windows asks the user about. */
  async stopAsAdministrator(listener: Listener): Promise<void> {
    await PortsService.StopAsAdministrator(listener.processId);
    await this.refresh();
  }
}
