import { Component, computed, inject, input, output } from '@angular/core';
import type { Schedule } from '@backend/features/schedules';
import { readFailure } from '@core/runtime/failure';
import { ProjectsStore } from '@core/workspace/projects-store';
import { AgentIcon } from '@shared/agent-icon/agent-icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { describeRecurrence, momentLabel } from '../schedule-times';

/** One scheduled task: when it runs, how its last run went, and its actions. */
@Component({
  selector: 'app-schedule-list-item',
  imports: [AgentIcon, IconButton, TranslatePipe],
  templateUrl: './schedule-list-item.html',
  styleUrl: './schedule-list-item.css',
})
export class ScheduleListItem {
  readonly schedule = input.required<Schedule>();
  readonly ran = output<void>();
  readonly toggled = output<void>();
  readonly edited = output<void>();
  readonly removed = output<void>();
  /** The user asks for the task of the last run. */
  readonly opened = output<void>();

  private readonly projects = inject(ProjectsStore);
  private readonly i18n = inject(I18nStore);

  protected readonly projectName = computed(
    () => this.projects.find(this.schedule().projectId)?.name ?? '',
  );
  protected readonly recurrence = computed(() =>
    describeRecurrence(this.schedule().recurrence, this.i18n.language()),
  );
  /** Typed failures arrive as JSON. */
  protected readonly failure = computed(() => readFailure(this.schedule().lastError).message);

  protected moment(value: string): string {
    return momentLabel(value, this.i18n.language());
  }
}
