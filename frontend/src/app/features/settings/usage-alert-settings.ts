import { Component, signal } from '@angular/core';
import { Service as UsageService, type AlertSettings } from '@backend/features/usage';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control';

/** The projected shares that can warn; 100 waits for the limit itself. */
export const USAGE_ALERT_THRESHOLDS: SegmentOption<string>[] = [
  { value: '100', label: 'At the limit' },
  { value: '90', label: '90%' },
  { value: '80', label: '80%' },
  { value: '70', label: '70%' },
];

const DEFAULT_SETTINGS: AlertSettings = { fiveHour: true, sevenDay: true, threshold: 100 };

/**
 * Which Claude limits warn when the pace of the tokens would fill them before
 * they reset, and from which share.
 */
@Component({
  selector: 'app-usage-alert-settings',
  imports: [TranslatePipe, SegmentedControl],
  template: `
    <h3 class="card-title">{{ 'Heavy token usage' | t }}</h3>
    <div class="card">
      <label class="row">
        <span class="row-text">
          <span class="row-label">{{ '5-hour limit' | t }}</span>
          <span class="row-hint">{{
            'Warns when the pace would reach it before the reset.' | t
          }}</span>
        </span>
        <input
          type="checkbox"
          class="switch"
          [checked]="settings().fiveHour"
          (change)="save({ fiveHour: $any($event.target).checked })"
        />
      </label>
      <label class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Weekly limit' | t }}</span>
          <span class="row-hint">{{
            'Warns when the pace would reach it before the reset.' | t
          }}</span>
        </span>
        <input
          type="checkbox"
          class="switch"
          [checked]="settings().sevenDay"
          (change)="save({ sevenDay: $any($event.target).checked })"
        />
      </label>
      <div class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Warn from' | t }}</span>
          <span class="row-hint">{{
            'The share of the limit expected at the reset, at the current pace.' | t
          }}</span>
        </span>
        <app-segmented-control
          [options]="thresholds"
          [value]="'' + settings().threshold"
          (valueChange)="save({ threshold: +$event })"
        />
      </div>
    </div>
  `,
  styleUrls: ['./settings-section.css', './settings-card.css'],
})
export class UsageAlertSettings {
  protected readonly thresholds = USAGE_ALERT_THRESHOLDS;
  protected readonly settings = signal<AlertSettings>(DEFAULT_SETTINGS);

  constructor() {
    if (inDesktopHost()) {
      void UsageService.AlertSettings().then((settings) => this.settings.set(settings));
    }
  }

  protected async save(change: Partial<AlertSettings>): Promise<void> {
    const previous = this.settings();
    const next = { ...previous, ...change };
    this.settings.set(next);
    if (!inDesktopHost()) {
      return;
    }
    try {
      await UsageService.SetAlertSettings(next);
    } catch {
      this.settings.set(previous);
    }
  }
}
