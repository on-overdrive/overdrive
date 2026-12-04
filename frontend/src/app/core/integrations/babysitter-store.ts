import { Injectable, signal } from '@angular/core';
import {
  Service as BabysitterService,
  type Settings,
  type Status,
} from '@backend/features/babysitter';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';

/**
 * The pull requests Overdrive babysits: rebased onto their base, their
 * conflicts, failing checks and review feedback handed to the agent of their
 * task. Read again whenever the backend changes one.
 */
@Injectable({ providedIn: 'root' })
export class BabysitterStore {
  /** The babysitting of each babysat task, by task ID. */
  readonly statuses = signal<Record<string, Status>>({});
  readonly settings = signal<Settings>({ intervalMinutes: 5 });

  constructor() {
    if (!inDesktopHost()) {
      return;
    }
    void this.refresh();
    void BabysitterService.Settings().then((settings) => this.settings.set(settings));
    onRuntimeEvent('babysitter:changed', () => void this.refresh());
  }

  async refresh(): Promise<void> {
    const statuses = (await BabysitterService.Statuses()) ?? [];
    this.statuses.set(Object.fromEntries(statuses.map((status) => [status.taskId, status])));
  }

  async babysit(taskId: string): Promise<void> {
    await BabysitterService.Babysit(taskId);
    await this.refresh();
  }

  async stop(taskId: string): Promise<void> {
    await BabysitterService.Stop(taskId);
    await this.refresh();
  }

  checkNow(taskId: string): Promise<void> {
    return BabysitterService.CheckNow(taskId);
  }

  async saveSettings(settings: Settings): Promise<void> {
    await BabysitterService.SetSettings(settings);
    this.settings.set(await BabysitterService.Settings());
  }
}
