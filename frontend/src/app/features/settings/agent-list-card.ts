import { Component, computed, inject, input, output } from '@angular/core';
import type { Available, CLIUpdate } from '@backend/features/agents';
import { AgentUpdatesStore } from '@features/agent-updates/agent-updates-store';
import { AgentIcon } from '@shared/agent-icon';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Where an agent stands with its releases, a text of the interface. */
export function versionStatus(update: CLIUpdate): string {
  if (update.updateAvailable) {
    return '{version} is available';
  }
  return update.latestVersion ? 'Up to date' : 'Latest version unknown';
}

/**
 * The built-in agents, one row each with its version and its update; a click
 * opens the settings of the agent.
 */
@Component({
  selector: 'app-agent-list-card',
  imports: [TranslatePipe, AgentIcon, Icon],
  template: `
    <section>
      <h3 class="card-title">{{ 'Built-in agents' | t }}</h3>
      <div class="card">
        @for (agent of agents(); track agent.identifier) {
          <!-- A click anywhere on the row opens the agent, its update aside. -->
          <div
            class="row agent"
            [class.missing]="!agent.installed || agent.disabled"
            (click)="opened.emit(agent)"
          >
            <!-- The search opens an agent as it opens a tab, through its name. -->
            <button type="button" class="open" data-settings-tab>
              <app-agent-icon [provider]="agent.identifier" [size]="20" />
              <span class="row-text">
                <span class="row-label"
                  ><span class="name">{{ agent.displayName }}</span>
                  @if (updateOf(agent); as update) {
                    <span class="version">{{ update.installedVersion }}</span>
                  }
                </span>
                <span class="row-hint" [class.available]="updateOf(agent)?.updateAvailable">
                  @if (agent.disabled) {
                    {{ 'Turned off' | t }}
                  } @else if (updateOf(agent); as update) {
                    {{ status(update) | t: { version: update.latestVersion } }}
                  } @else {
                    {{ (agent.installed ? 'Installed' : 'Not installed') | t }}
                  }
                </span>
              </span>
            </button>
            @if (updateOf(agent); as update) {
              @if (update.updateAvailable) {
                <button
                  type="button"
                  class="button small primary"
                  [title]="update.updateCommand"
                  [disabled]="!!updates.updating()[update.identifier]"
                  (click)="$event.stopPropagation(); updates.update(update)"
                >
                  {{ (updates.updating()[update.identifier] ? 'Updating…' : 'Update') | t }}
                </button>
              }
            }
            <app-icon class="chevron" name="chevronRight" [size]="14" />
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
            [disabled]="updates.checking()"
            (click)="updates.check()"
          >
            {{ 'Check now' | t }}
          </button>
        </div>
      </div>
    </section>
  `,
  styleUrl: './settings-card.css',
  styles: `
    .row.agent {
      flex-wrap: nowrap;
      cursor: pointer;
      gap: var(--space-4);
      padding: 0 var(--space-6) 0 0;
    }
    .row.agent:hover {
      background: var(--color-hover);
    }
    .row.agent:first-child {
      border-radius: var(--radius-lg) var(--radius-lg) 0 0;
    }
    /* The whole row opens the agent, its update button aside. */
    .open {
      display: flex;
      flex: 1;
      align-items: center;
      gap: var(--space-5);
      min-width: 0;
      min-height: 52px;
      padding: var(--space-5) var(--space-6);
      border: none;
      background: none;
      color: inherit;
      font: inherit;
      text-align: left;
      cursor: pointer;
    }
    .missing app-agent-icon,
    .missing .row-label {
      opacity: 0.55;
    }
    .version {
      margin-left: var(--space-3);
      color: var(--color-text-subtle);
      font-weight: 400;
    }
    .row-hint.available {
      color: var(--color-accent);
    }
    .chevron {
      flex: none;
      color: var(--color-text-subtle);
    }
  `,
})
export class AgentListCard {
  readonly agents = input.required<Available[]>();
  readonly opened = output<Available>();
  protected readonly updates = inject(AgentUpdatesStore);
  private readonly byAgent = computed(
    () => new Map(this.updates.updates().map((update) => [update.identifier, update])),
  );

  protected updateOf(agent: Available): CLIUpdate | undefined {
    return this.byAgent().get(agent.identifier);
  }

  protected readonly status = versionStatus;
}
