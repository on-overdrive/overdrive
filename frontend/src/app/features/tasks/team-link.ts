import { Component, computed, inject, input } from '@angular/core';
import type { Task } from '@backend/domain';
import { TeamsStore } from '@core/workspace/teams-store';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/**
 * Tells, above the agent of a pane, that it leads other tasks or which task
 * leads it, and goes there on a click.
 */
@Component({
  selector: 'app-team-link',
  imports: [Icon, TranslatePipe],
  template: `
    @if (members().length > 0) {
      <button
        type="button"
        class="link lead"
        [title]="'Tasks this agent leads' | t"
        (click)="openMembers($event)"
      >
        <app-icon name="share" [size]="11" />
        {{
          (members().length === 1 ? 'Lead · 1 task' : 'Lead · {count} tasks')
            | t: { count: members().length }
        }}
      </button>
    }
    @if (lead(); as lead) {
      <button
        type="button"
        class="link"
        [title]="'Go to the task that leads this one' | t"
        (click)="go($event, lead)"
      >
        ↳ {{ 'Led by {name}' | t: { name: teams.nameOf(lead) } }}
      </button>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-wrap: wrap;
      gap: var(--space-3);
      min-width: 0;
    }
    :host:empty {
      display: none;
    }
    .link {
      display: inline-flex;
      align-items: center;
      gap: var(--space-2);
      min-width: 0;
      max-width: 100%;
      height: 18px;
      padding: 0 var(--space-3);
      overflow: hidden;
      border: none;
      border-radius: 9px;
      background: var(--color-hover);
      color: var(--color-text-muted);
      font-size: var(--text-xs);
      text-overflow: ellipsis;
      white-space: nowrap;
      cursor: pointer;
    }
    .link:hover {
      color: var(--color-text-strong);
    }
    .lead {
      background: var(--color-accent-soft);
      color: var(--color-accent);
      font-weight: 600;
    }
  `,
})
export class TeamLink {
  readonly task = input.required<Task>();
  /** The terminal of an agent, to tell about it alone; empty for the whole workspace. */
  readonly terminalId = input('');
  protected readonly teams = inject(TeamsStore);
  protected readonly members = computed(() => this.teams.membersOf(this.task(), this.terminalId()));
  /** The lead hears from the first agent of a member only. */
  protected readonly lead = computed(() =>
    !this.terminalId() || this.teams.isFirstAgent(this.task(), this.terminalId())
      ? this.teams.leadOf(this.task())
      : undefined,
  );

  protected openMembers(event: MouseEvent): void {
    this.teams.openMembers(event, this.members());
  }

  protected go(event: MouseEvent, task: Task): void {
    this.teams.goTo(event, task);
  }
}
