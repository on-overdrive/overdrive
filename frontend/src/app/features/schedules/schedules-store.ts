import { Injectable, signal } from '@angular/core';
import { Service as SchedulesService, type Schedule } from '@backend/features/schedules';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';

/** The scheduled tasks, read again whenever the backend changes one. */
@Injectable({ providedIn: 'root' })
export class SchedulesStore {
  readonly schedules = signal<Schedule[]>([]);

  constructor() {
    void this.refresh();
    onRuntimeEvent('schedules:changed', () => void this.refresh());
  }

  async refresh(): Promise<void> {
    if (inDesktopHost()) {
      this.schedules.set((await SchedulesService.List()) ?? []);
    }
  }

  async save(schedule: Schedule): Promise<void> {
    await SchedulesService.Save(schedule);
    await this.refresh();
  }

  async setEnabled(id: string, enabled: boolean): Promise<void> {
    await SchedulesService.SetEnabled(id, enabled);
    await this.refresh();
  }

  async remove(id: string): Promise<void> {
    await SchedulesService.Delete(id);
    await this.refresh();
  }

  async runNow(id: string): Promise<void> {
    await SchedulesService.RunNow(id);
    await this.refresh();
  }
}
