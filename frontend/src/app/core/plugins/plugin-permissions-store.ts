import { Injectable, signal } from '@angular/core';
import {
  Service as PluginsService,
  type Decision,
  type PermissionRequest,
} from '@backend/features/plugins';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';

/** The calls of plugin code waiting for the user to allow them. */
@Injectable({ providedIn: 'root' })
export class PluginPermissionsStore {
  readonly requests = signal<PermissionRequest[]>([]);

  constructor() {
    void this.refresh();
    onRuntimeEvent('plugins:permission-requested', () => void this.refresh());
    onRuntimeEvent('plugins:permission-decided', () => void this.refresh());
  }

  async refresh(): Promise<void> {
    if (!inDesktopHost()) {
      return;
    }
    this.requests.set((await PluginsService.PermissionRequests()) ?? []);
  }

  async decide(requestID: string, decision: Decision): Promise<void> {
    await PluginsService.DecidePermission(requestID, decision);
    await this.refresh();
  }
}
