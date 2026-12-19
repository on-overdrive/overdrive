import { Component, inject, input, output } from '@angular/core';
import { I18nStore } from '@shared/i18n/i18n-store';
import { Icon, type IconName } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** A section of the screen of a bot. */
export type BotSection = 'identity' | 'agent' | 'tools' | 'triggers' | 'activity';

/** A section with its name and icon. */
export interface BotSectionEntry {
  section: BotSection;
  label: string;
  icon: IconName;
}

/** The sections a new bot has, and those only a bot that exists has. */
export const DRAFT_SECTIONS: BotSectionEntry[] = [
  { section: 'identity', label: 'Identity', icon: 'bot' },
  { section: 'agent', label: 'Agent & model', icon: 'agent' },
  { section: 'tools', label: 'Skills & tools', icon: 'toolbox' },
];
export const HISTORY_SECTIONS: BotSectionEntry[] = [
  { section: 'triggers', label: 'Triggers', icon: 'bell' },
  { section: 'activity', label: 'Activity', icon: 'clock' },
];

/** The sections of a bot as a column on the left, a row of tabs on a narrow screen. */
@Component({
  selector: 'app-bot-settings-navigation',
  imports: [TranslatePipe, Icon],
  host: { role: 'navigation', '[attr.aria-label]': "i18n.t('Sections of the bot')" },
  template: `
    @for (entry of entries(); track entry.section) {
      <button
        type="button"
        [attr.aria-current]="entry.section === current() ? 'page' : null"
        (click)="picked.emit(entry.section)"
      >
        <app-icon [name]="entry.icon" [size]="16" />
        <span>{{ entry.label | t }}</span>
      </button>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-1);
    }
    button {
      display: flex;
      align-items: center;
      gap: var(--space-4);
      height: 32px;
      padding: 0 var(--space-4);
      border: none;
      border-radius: var(--radius-md);
      background: none;
      color: var(--color-text-muted);
      text-align: left;
      white-space: nowrap;
      cursor: pointer;
    }
    button:hover {
      background: var(--color-hover);
      color: var(--color-text-strong);
    }
    button[aria-current='page'] {
      background: var(--color-selection);
      color: var(--color-text-strong);
      font-weight: 500;
    }
    button[aria-current='page'] app-icon {
      color: var(--color-accent);
    }
  `,
})
export class BotSettingsNavigation {
  protected readonly i18n = inject(I18nStore);
  readonly entries = input.required<BotSectionEntry[]>();
  readonly current = input.required<BotSection>();
  readonly picked = output<BotSection>();
}
