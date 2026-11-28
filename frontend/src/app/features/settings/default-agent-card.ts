import { Component, inject } from '@angular/core';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { AgentIcon } from '@shared/agent-icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Which agent new tasks start with: one chosen here, or the one used last. */
@Component({
  selector: 'app-default-agent-card',
  imports: [TranslatePipe, AgentIcon],
  template: `
    <div class="card">
      <label class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Default agent' | t }}</span>
          <span class="row-hint">{{
            'New tasks start with it; the new task dialog can still pick another.' | t
          }}</span>
        </span>
        <span class="control">
          @if (agents.chosenDefault(); as chosen) {
            <app-agent-icon [provider]="chosen" [size]="16" />
          }
          <select
            class="select-input"
            [value]="agents.chosenDefault()"
            (change)="choose($any($event.target).value)"
          >
            <option value="" [selected]="agents.chosenDefault() === ''">
              {{ 'Last used' | t }}
            </option>
            @for (agent of agents.providers(); track agent.identifier) {
              <option
                [value]="agent.identifier"
                [disabled]="!agent.installed"
                [selected]="agent.identifier === agents.chosenDefault()"
              >
                {{ agent.displayName }}{{ agent.installed ? '' : ' — ' + ('not installed' | t) }}
              </option>
            }
          </select>
        </span>
      </label>
    </div>
  `,
  styleUrl: './settings-card.css',
  styles: `
    :host {
      display: block;
    }
    .control {
      display: flex;
      align-items: center;
      gap: var(--space-4);
    }
    select {
      width: 200px;
      flex: none;
    }
  `,
})
export class DefaultAgentCard {
  protected readonly agents = inject(AgentsStore);
  private readonly toasts = inject(ToastStore);

  protected async choose(identifier: string): Promise<void> {
    try {
      await this.agents.chooseDefault(identifier);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
