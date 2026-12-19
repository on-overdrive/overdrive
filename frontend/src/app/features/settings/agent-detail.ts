import {
  Component,
  ElementRef,
  afterNextRender,
  computed,
  inject,
  input,
  output,
} from '@angular/core';
import type { Available, Catalog, ConfigurationFile, Options } from '@backend/features/agents';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { AgentUpdatesStore } from '@features/agent-updates/agent-updates-store';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { versionStatus } from './agent-list-card';
import { AgentOptionsCard } from './agent-options-card';
import { ClaudeAccountsCard } from './claude-accounts-card';

/** The agent whose settings hold the Claude accounts. */
const CLAUDE_CODE = 'claude-code';

/** The settings of one built-in agent: its version, how it starts, its accounts. */
@Component({
  selector: 'app-agent-detail',
  imports: [TranslatePipe, Icon, AgentOptionsCard, ClaudeAccountsCard],
  template: `
    <nav class="trail" [attr.aria-label]="'Agents' | t">
      <!-- The search leaves an agent through this button for another one. -->
      <button type="button" class="back" data-settings-back (click)="closed.emit()">
        <app-icon name="chevronLeft" [size]="14" />
        {{ 'Agents' | t }}
      </button>
      <span class="separator" aria-hidden="true">/</span>
      <span class="current" data-settings-tab="shown" aria-current="page"
        ><span class="name">{{ agent().displayName }}</span></span
      >
    </nav>
    @if (agent().installed) {
      <div class="card">
        <label class="row">
          <span class="row-text">
            <span class="row-label">{{ 'Offer this agent' | t }}</span>
            <span class="row-hint">{{
              'Turned off, it is no longer offered for new tasks, new agents or transfers. It stays installed, and its conversations still resume.'
                | t
            }}</span>
          </span>
          <input
            type="checkbox"
            class="switch"
            [checked]="!agent().disabled"
            (change)="setEnabled($any($event.target).checked)"
          />
        </label>
        @if (update(); as update) {
          <div class="row">
            <span class="row-text">
              <span class="version">{{ agent().displayName }} {{ update.installedVersion }}</span>
              <span class="row-hint" [class.available]="update.updateAvailable">{{
                status(update) | t: { version: update.latestVersion }
              }}</span>
            </span>
            @if (update.updateAvailable) {
              <button
                type="button"
                class="button small primary"
                [title]="update.updateCommand"
                [disabled]="!!updates.updating()[update.identifier]"
                (click)="updates.update(update)"
              >
                {{ (updates.updating()[update.identifier] ? 'Updating…' : 'Update') | t }}
              </button>
            }
          </div>
        }
      </div>
    }
    <app-agent-options-card
      [agent]="agent()"
      [catalog]="catalog()"
      [options]="options()"
      [configurationFiles]="configurationFiles()"
      (configurationCreated)="configurationCreated.emit()"
    />
    @if (agent().identifier === claudeCode) {
      <app-claude-accounts-card />
    }
  `,
  styleUrl: './settings-card.css',
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-6);
    }
    .trail {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      font-size: var(--text-md);
    }
    .back {
      display: inline-flex;
      align-items: center;
      gap: var(--space-2);
      padding: var(--space-1) var(--space-2);
      border: none;
      border-radius: var(--radius-sm);
      background: none;
      color: var(--color-text-muted);
      font: inherit;
      cursor: pointer;
    }
    .back:hover {
      background: var(--color-hover);
      color: var(--color-text-strong);
    }
    .separator {
      color: var(--color-text-subtle);
    }
    .current {
      color: var(--color-text-strong);
      font-weight: 600;
    }
    .version {
      color: var(--color-text-strong);
      font-weight: 500;
    }
    .row-hint.available {
      color: var(--color-accent);
    }
  `,
})
export class AgentDetail {
  readonly agent = input.required<Available>();
  readonly catalog = input.required<Catalog>();
  readonly options = input<Options | undefined>();
  readonly configurationFiles = input<ConfigurationFile[]>([]);
  readonly closed = output<void>();
  readonly configurationCreated = output<void>();

  protected readonly updates = inject(AgentUpdatesStore);
  protected readonly update = computed(() =>
    this.updates.updates().find((update) => update.identifier === this.agent().identifier),
  );
  private readonly agents = inject(AgentsStore);
  private readonly toasts = inject(ToastStore);
  protected readonly claudeCode = CLAUDE_CODE;
  protected readonly status = versionStatus;

  protected async setEnabled(enabled: boolean): Promise<void> {
    try {
      await this.agents.setEnabled(this.agent().identifier, enabled);
      // An agent turned on again has its version read; one turned off leaves the list.
      await this.updates.check();
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  constructor() {
    // The agent opens at its top, wherever the list was scrolled.
    const host = inject<ElementRef<HTMLElement>>(ElementRef);
    afterNextRender(() => host.nativeElement.scrollIntoView({ block: 'start' }));
  }
}
