import { Component, inject, signal } from '@angular/core';
import { PanelsStore } from '@core/workspace/panels-store';
import { DialogFrame } from '@shared/dialog-frame';
import { GeneralSettings } from './general-settings';
import { AppearanceSettings } from './appearance-settings';
import { CustomAgentSettings } from './custom-agent-settings';
import { NotificationSettings } from './notification-settings';
import { PluginList } from './plugin-list';
import { ProfileSettings } from './profile-settings';
import { ScriptSettings } from './script-settings';
import { JiraSettings } from './jira-settings';

type SettingsSection =
  | 'general'
  | 'appearance'
  | 'notifications'
  | 'agents'
  | 'profiles'
  | 'scripts'
  | 'integrations'
  | 'plugins';

const SECTIONS: { identifier: SettingsSection; label: string }[] = [
  { identifier: 'general', label: 'General' },
  { identifier: 'appearance', label: 'Appearance' },
  { identifier: 'notifications', label: 'Notifications' },
  { identifier: 'agents', label: 'Custom agents' },
  { identifier: 'profiles', label: 'Context profiles' },
  { identifier: 'scripts', label: 'Scripts' },
  { identifier: 'integrations', label: 'Integrations' },
  { identifier: 'plugins', label: 'Plugins' },
];

/** The settings, one section at a time. */
@Component({
  selector: 'app-settings-dialog',
  imports: [
    DialogFrame,
    GeneralSettings,
    AppearanceSettings,
    NotificationSettings,
    CustomAgentSettings,
    ProfileSettings,
    ScriptSettings,
    JiraSettings,
    PluginList,
  ],
  template: `
    <app-dialog-frame title="Settings" [width]="780" (closed)="panels.settingsOpen.set(false)">
      <div class="layout">
        <nav>
          @for (section of sections; track section.identifier) {
            <button
              type="button"
              [attr.aria-current]="section.identifier === current() ? 'page' : null"
              (click)="current.set(section.identifier)"
            >
              {{ section.label }}
            </button>
          }
        </nav>
        <div class="section">
          @switch (current()) {
            @case ('general') {
              <app-general-settings />
            }
            @case ('appearance') {
              <app-appearance-settings />
            }
            @case ('notifications') {
              <app-notification-settings />
            }
            @case ('agents') {
              <app-custom-agent-settings />
            }
            @case ('profiles') {
              <app-profile-settings />
            }
            @case ('scripts') {
              <app-script-settings />
            }
            @case ('integrations') {
              <app-jira-settings />
            }
            @case ('plugins') {
              <app-plugin-list />
            }
          }
        </div>
      </div>
    </app-dialog-frame>
  `,
  styles: `
    .layout {
      display: grid;
      grid-template-columns: 160px 1fr;
      gap: var(--space-6);
      min-height: 380px;
    }
    nav {
      display: flex;
      flex-direction: column;
      gap: var(--space-1);
    }
    nav button {
      padding: var(--space-3) var(--space-4);
      border: none;
      border-radius: var(--radius-md);
      background: none;
      color: var(--color-text-muted);
      text-align: left;
      cursor: pointer;
    }
    nav button:hover {
      background: var(--color-hover);
    }
    nav button[aria-current='page'] {
      background: var(--color-selection);
      color: var(--color-text-strong);
    }
    .section {
      min-width: 0;
    }
  `,
})
export class SettingsDialog {
  protected readonly panels = inject(PanelsStore);
  protected readonly sections = SECTIONS;
  protected readonly current = signal<SettingsSection>(
    SECTIONS.some((section) => section.identifier === this.panels.settingsSection())
      ? (this.panels.settingsSection() as SettingsSection)
      : 'general',
  );
}
