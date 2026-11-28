import { Component, computed, inject, signal } from '@angular/core';
import { Service as TasksService } from '@backend/features/tasks';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { FetchStore } from '@core/workspace/fetch-store';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control';

/** Minutes between two fetches of the remotes; zero never fetches. */
const FETCH_INTERVALS: SegmentOption<string>[] = [
  { value: '0', label: 'Never' },
  { value: '1', label: '1 min' },
  { value: '5', label: '5 min' },
  { value: '15', label: '15 min' },
  { value: '60', label: '1 hour' },
];

/** Preferences of the whole application, such as resuming agents on launch. */
@Component({
  selector: 'app-general-settings',
  imports: [SegmentedControl],
  template: `
    <div class="card">
      <label class="row">
        <span class="row-text">
          <span class="row-label">Resume agents on launch</span>
          <span class="row-hint">Agents running at quit pick up their last session.</span>
        </span>
        <input
          type="checkbox"
          class="switch"
          [checked]="autoResume()"
          (change)="changeAutoResume($any($event.target).checked)"
        />
      </label>
      <div class="row">
        <span class="row-text">
          <span class="row-label">Fetch the remotes</span>
          <span class="row-hint">Shows what each branch can pull.</span>
        </span>
        <app-segmented-control
          [options]="fetchIntervals"
          [value]="fetchInterval()"
          (valueChange)="changeFetchInterval($event)"
        />
      </div>
    </div>
  `,
  styleUrls: ['./settings-section.css', './settings-card.css'],
})
export class GeneralSettings {
  private readonly fetches = inject(FetchStore);
  protected readonly autoResume = signal(false);
  protected readonly fetchIntervals = FETCH_INTERVALS;
  protected readonly fetchInterval = computed(() => String(this.fetches.intervalMinutes()));

  constructor() {
    if (inDesktopHost()) {
      void TasksService.AutoResume().then((enabled) => this.autoResume.set(enabled));
    }
  }

  protected async changeAutoResume(enabled: boolean): Promise<void> {
    this.autoResume.set(enabled);
    if (inDesktopHost()) {
      await TasksService.SetAutoResume(enabled);
    }
  }

  protected changeFetchInterval(minutes: string): void {
    if (inDesktopHost()) {
      void this.fetches.changeInterval(Number(minutes));
    }
  }
}
