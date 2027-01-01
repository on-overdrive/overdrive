import { Component, computed, inject, input } from '@angular/core';
import type { Task } from '@backend/domain';
import { TeamsStore } from '@core/workspace/teams-store';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/**
 * Tells, above the agent of a pane, that it leads other tasks or which task
 * leads it, and goes there on a click.
 */
@Component({
  selector: 'app-team-link',
  imports: [Icon, TranslatePipe],
  templateUrl: './team-link.html',
  styleUrl: './team-link.css',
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
