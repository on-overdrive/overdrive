import { Component, signal } from '@angular/core';
import { Service as TasksService } from '@backend/features/tasks';
import { inDesktopHost } from '@core/runtime/desktop-host';

/** Preferences of the whole application, such as resuming agents on launch. */
@Component({
  selector: 'app-general-settings',
  template: `
    <h3>General</h3>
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
    .toggle > span {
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
  protected readonly autoResume = signal(false);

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
}
