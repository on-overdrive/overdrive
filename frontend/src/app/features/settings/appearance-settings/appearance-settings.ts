import { Component, inject } from '@angular/core';
import type { AppearancePreference } from '@core/theme/theme-definition';
import { ThemeStore } from '@core/theme/theme-store';
import { FontSettings } from '../font-settings/font-settings';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control/segmented-control';
import { FontSizeCard } from '../font-size-card/font-size-card';
import { MotionCard } from '../motion-card/motion-card';
import { TaskCardSettings } from '../task-card-settings/task-card-settings';
import { ThemePicker } from '../theme-picker/theme-picker';

/** Light, dark or the appearance of the system, for the settings and the welcome. */
export const APPEARANCE_OPTIONS: SegmentOption<AppearancePreference>[] = [
  { value: 'system', label: 'System', icon: 'monitor' },
  { value: 'light', label: 'Light', icon: 'sun' },
  { value: 'dark', label: 'Dark', icon: 'moon' },
];

/** Light, dark or system appearance, the font size and fonts, custom themes and the task cards. */
@Component({
  selector: 'app-appearance-settings',
  imports: [
    FontSettings,
    SegmentedControl,
    FontSizeCard,
    MotionCard,
    TaskCardSettings,
    ThemePicker,
  ],
  template: `
    <app-segmented-control
      [options]="options"
      [value]="themeStore.preference()"
      (valueChange)="themeStore.setPreference($event)"
    />
    <app-font-size-card />
    <app-motion-card />
    <app-theme-picker />
    <app-font-settings />
    <app-task-card-settings />
  `,
  styleUrl: '../settings-section.css',
})
export class AppearanceSettings {
  protected readonly themeStore = inject(ThemeStore);
  protected readonly options = APPEARANCE_OPTIONS;
}
