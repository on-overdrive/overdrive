import { Component, inject } from '@angular/core';
import type { CLIUpdate } from '@backend/features/agents';
import { AgentUpdatesStore } from '@features/agent-updates/agent-updates-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The version of each agent command line, with its update when one is out. */
@Component({
  selector: 'app-agent-updates-card',
  imports: [TranslatePipe],
  template: `
    @if (store.updates().length > 0) {
      <section>
        <h3 class="card-title">{{ 'Versions' | t }}</h3>
        <div class="card">
          @for (update of store.updates(); track update.identifier) {
            <div class="row">
              <span class="row-text">
                <span class="row-label"
                  >{{ update.displayName }} {{ update.installedVersion }}</span
                >
                <span class="row-hint" [class.available]="update.updateAvailable">{{
                  status(update) | t: { version: update.latestVersion }
                }}</span>
              </span>
              @if (update.updateAvailable) {
                <button
                  type="button"
                  class="button small primary"
                  [title]="update.updateCommand"
                  [disabled]="!!store.updating()[update.identifier]"
                  (click)="store.update(update)"
                >
                  {{ (store.updating()[update.identifier] ? 'Updating…' : 'Update') | t }}
                </button>
              }
            </div>
          }
          <div class="row">
            <span class="row-text">
              <span class="row-hint">{{
                'Read at launch and every six hours, from where each agent publishes its releases.'
                  | t
              }}</span>
            </span>
            <button
              type="button"
              class="button small"
              [disabled]="store.checking()"
              (click)="store.check()"
            >
              {{ 'Check now' | t }}
            </button>
          </div>
        </div>
      </section>
    }
  `,
  styleUrl: './settings-card.css',
  styles: `
    .row-hint.available {
      color: var(--color-accent);
    }
  `,
})
export class AgentUpdatesCard {
  protected readonly store = inject(AgentUpdatesStore);

  protected status(update: CLIUpdate): string {
    if (update.updateAvailable) {
      return '{version} is available';
    }
    return update.latestVersion ? 'Up to date' : 'Latest version unknown';
  }
}
