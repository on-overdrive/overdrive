import { Component, computed, DestroyRef, inject, input, signal } from '@angular/core';
import { Owner } from '@backend/features/workflows';
import { AgentsStore } from '@core/workspace/agents-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { timeSince } from '@shared/time-since';
import type { FactoryTask } from '../factory-task';

const CLOCK_INTERVAL_MILLISECONDS = 30_000;

/** Where a task is: its project, and who has it since when. */
@Component({
  selector: 'app-task-place',
  templateUrl: './task-place.html',
  styleUrl: './task-place.css',
})
export class TaskPlace {
  private readonly agents = inject(AgentsStore);
  private readonly projects = inject(ProjectsStore);
  private readonly i18n = inject(I18nStore);

  readonly entry = input.required<FactoryTask>();
  /** When the task came to the state it is in; empty when unknown. */
  readonly since = input('');

  private readonly now = signal(Date.now());
  protected readonly line = computed(() => {
    const { task, owner, stage } = this.entry();
    const forUser = owner === Owner.OwnerHuman && !stage.final;
    return [
      this.projects.find(task.projectId)?.name,
      forUser ? this.i18n.t('You') : this.agents.displayName(task.providerIdentifier),
      this.since() && timeSince(this.since(), this.i18n.language(), this.now()),
    ]
      .filter(Boolean)
      .join(' · ');
  });

  constructor() {
    const clock = setInterval(() => this.now.set(Date.now()), CLOCK_INTERVAL_MILLISECONDS);
    inject(DestroyRef).onDestroy(() => clearInterval(clock));
  }
}
