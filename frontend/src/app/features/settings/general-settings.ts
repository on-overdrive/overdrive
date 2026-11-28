import { Component, computed, inject, signal } from '@angular/core';
import { Service as TasksService } from '@backend/features/tasks';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { FetchStore } from '@core/workspace/fetch-store';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control';

/** Minutes between two fetches of the remotes; zero never fetches. */
const FETCH_INTERVALS: SegmentOption<string>[] = [
  { value: '0', label: 'Never' },
  { value: '1', label: 'Every minute' },
  { value: '5', label: '5 minutes' },
  { value: '15', label: '15 minutes' },
  { value: '60', label: 'Hourly' },
];

/** Preferences of the whole application, such as resuming agents on launch. */
@Component({
  selector: 'app-general-settings',
  imports: [SegmentedControl],
  template: `
    <label class="toggle">
      <input
        type="checkbox"
        [checked]="autoResume()"
        (change)="changeAutoResume($any($event.target).checked)"
      />
      <span>
        <span class="label">Resume agents on launch</span>
        <span class="muted">
          Agents still running when Overdrive quits resume their last session the next time it
          opens, each in its own tab.
        </span>
      </span>
    </label>
    <div class="setting">
      <span>
        <span class="label">Fetch the remotes</span>
        <span class="muted">
          How often Overdrive fetches the projects of the sidebar, so each branch shows what it can
          pull.
        </span>
      </span>
      <app-segmented-control
        [options]="fetchIntervals"
        [value]="fetchInterval()"
        (valueChange)="changeFetchInterval($event)"
      />
    </div>
  `,
  styleUrl: './settings-section.css',
  styles: `
    .toggle {
      display: flex;
      align-items: flex-start;
      gap: var(--space-4);
    }
    .toggle input {
      margin-top: 3px;
    }
    .setting {
      display: flex;
      flex-direction: column;
      align-items: flex-start;
      gap: var(--space-4);
    }
    .toggle > span,
    .setting > span {
      display: flex;
      flex-direction: column;
      gap: var(--space-1);
    }
    .label {
      color: var(--color-text-strong);
      font-weight: 500;
    }
  `,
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
