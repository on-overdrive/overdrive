import {
  Component,
  type ElementRef,
  computed,
  effect,
  inject,
  input,
  linkedSignal,
  output,
  signal,
  untracked,
  viewChild,
} from '@angular/core';
import { ConnectionsStore, type ConnectedService } from '@core/integrations/connections-store';
import { SSHConnectionsStore } from '@core/integrations/ssh-connections-store';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { searchSettings, type SettingsMatch } from '../settings-search';
import { SETTINGS_GROUPS, type SettingsSection } from '../settings-sections';

/**
 * The pages of the settings by group, and a field searching every setting,
 * whose results take the place of the pages.
 */
@Component({
  selector: 'app-settings-navigation',
  imports: [Icon, IconButton, TranslatePipe],
  host: {
    role: 'navigation',
    '[attr.aria-label]': "i18n.t('Settings sections')",
    '(document:keydown)': 'focusOnShortcut($event)',
  },
  templateUrl: './settings-navigation.html',
  styleUrl: './settings-navigation.css',
})
export class SettingsNavigation {
  readonly current = input.required<SettingsSection>();
  readonly picked = output<SettingsMatch>();

  protected readonly i18n = inject(I18nStore);
  protected readonly groups = SETTINGS_GROUPS;
  private readonly connections = inject(ConnectionsStore);
  private readonly ssh = inject(SSHConnectionsStore);
  /** How many services work on each page of the integrations. */
  protected readonly configured = computed<Partial<Record<SettingsSection, number>>>(() => {
    const connected = this.connections.connected();
    const count = (...services: ConnectedService[]): number =>
      services.filter((service) => connected.has(service)).length;
    return {
      gitServer: count('github', 'gitlab', 'gitea'),
      continuousIntegration: count('jenkins', 'sonar'),
      issues: count('jira', 'linear'),
      ssh: this.ssh.connections().length,
    };
  });
  private readonly search = viewChild.required<ElementRef<HTMLInputElement>>('search');
  protected readonly query = signal('');
  protected readonly searching = computed(() => this.query().trim() !== '');
  protected readonly matches = computed(() =>
    searchSettings(this.query(), (text) => this.i18n.t(text)),
  );
  /** The result Enter opens, the first one after each keystroke. */
  protected readonly active = linkedSignal({ source: this.matches, computation: () => 0 });

  constructor() {
    // Tested each time the settings open, and when a service is added.
    effect(() => {
      this.connections.testable();
      untracked(() => void this.connections.testAll());
    });
  }

  protected navigate(event: KeyboardEvent): void {
    const matches = this.matches();
    if (event.key === 'Escape' && this.query()) {
      // Clears the search first; the next one closes the settings.
      event.preventDefault();
      this.query.set('');
    } else if ((event.key === 'ArrowDown' || event.key === 'ArrowUp') && matches.length) {
      event.preventDefault();
      const step = event.key === 'ArrowDown' ? 1 : -1;
      this.active.update((index) => (index + step + matches.length) % matches.length);
      document
        .getElementById(`settings-result-${this.active()}`)
        ?.scrollIntoView({ block: 'nearest' });
    } else if (event.key === 'Enter' && !event.isComposing && matches.length) {
      event.preventDefault();
      this.picked.emit(matches[this.active()]);
    }
  }

  /** Ctrl+F or Cmd+F searches, except in a code editor, which has its own search. */
  protected focusOnShortcut(event: KeyboardEvent): void {
    const inEditor = (event.target as HTMLElement | null)?.closest?.('.cm-editor');
    if (event.key.toLowerCase() !== 'f' || !(event.ctrlKey || event.metaKey) || inEditor) {
      return;
    }
    event.preventDefault();
    this.search().nativeElement.select();
  }
}
