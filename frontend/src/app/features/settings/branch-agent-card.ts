import { Component, inject } from '@angular/core';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Whether clicking the branch of a project starts an agent there. */
@Component({
  selector: 'app-branch-agent-card',
  imports: [TranslatePipe],
  template: `
    <div class="card">
      <label class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Start an agent from the branch of a project' | t }}</span>
          <span class="row-hint">{{
            'Clicking the branch in the sidebar opens an agent when none runs there, instead of a terminal.'
              | t
          }}</span>
        </span>
        <input
          type="checkbox"
          class="switch"
          [checked]="agents.startsOnBranch()"
          (change)="change($any($event.target).checked)"
        />
      </label>
    </div>
  `,
  styleUrl: './settings-card.css',
  styles: `
    :host {
      display: block;
    }
  `,
})
export class BranchAgentCard {
  protected readonly agents = inject(AgentsStore);
  private readonly toasts = inject(ToastStore);

  protected async change(enabled: boolean): Promise<void> {
    try {
      await this.agents.changeStartsOnBranch(enabled);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
