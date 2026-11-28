import { Component, computed, inject, signal } from '@angular/core';
import { Service as TasksService } from '@backend/features/tasks';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { UpdateStore } from '@core/updates/update-store';
import { FetchStore } from '@core/workspace/fetch-store';
import { I18nStore, type LanguageChoice } from '@shared/i18n/i18n-store';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { formatVersion } from '@shared/version-label';

/** The languages of the interface, each named in itself. */
const LANGUAGES: SegmentOption<LanguageChoice>[] = [
  { value: 'system', label: 'Auto' },
  { value: 'en', label: 'English' },
  { value: 'fr', label: 'Français' },
  { value: 'es', label: 'Español' },
  { value: 'zh', label: '中文' },
  { value: 'ar', label: 'العربية' },
];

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
  imports: [TranslatePipe, SegmentedControl],
  template: `
    <div class="card">
      <label class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Resume agents on launch' | t }}</span>
          <span class="row-hint">{{
            'Agents running at quit pick up their last session.' | t
          }}</span>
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
          <span class="row-label">{{ 'Fetch the remotes' | t }}</span>
          <span class="row-hint">{{ 'Shows what each branch can pull.' | t }}</span>
        </span>
        <app-segmented-control
          [options]="fetchIntervals"
          [value]="fetchInterval()"
          (valueChange)="changeFetchInterval($event)"
        />
      </div>
      <div class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Language' | t }}</span>
          <span class="row-hint">{{ 'Auto follows the language of the computer.' | t }}</span>
        </span>
        <app-segmented-control
          [options]="languages"
          [value]="i18n.choice()"
          (valueChange)="i18n.choose($event)"
        />
      </div>
      <label class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Check for updates' | t }}</span>
          <span class="row-hint">{{
            'overdrive {version} · an update never interrupts a session.'
              | t: { version: version() }
          }}</span>
        </span>
        <button type="button" class="button small" (click)="updates.check()">
          {{ 'Check now' | t }}
        </button>
        <input
          type="checkbox"
          class="switch"
          [attr.aria-label]="'Check for updates automatically' | t"
          [checked]="updates.automaticChecks()"
          (change)="updates.setAutomaticChecks($any($event.target).checked)"
        />
      </label>
    </div>
  `,
  styleUrls: ['./settings-section.css', './settings-card.css'],
})
export class GeneralSettings {
  private readonly fetches = inject(FetchStore);
  protected readonly i18n = inject(I18nStore);
  protected readonly updates = inject(UpdateStore);
  protected readonly version = computed(() => formatVersion(this.updates.currentVersion()));
  protected readonly languages = LANGUAGES;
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
