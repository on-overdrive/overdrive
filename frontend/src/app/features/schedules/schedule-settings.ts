import { Component, inject, signal, viewChild } from '@angular/core';
import { RecurrenceKind, type Schedule } from '@backend/features/schedules';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { EmptyState } from '@shared/empty-state';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ScheduleForm } from './schedule-form';
import { ScheduleListItem } from './schedule-list-item';
import { SchedulesStore } from './schedules-store';

/** The scheduled tasks, in the settings: their list, or the form of one of them. */
@Component({
  selector: 'app-schedule-settings',
  imports: [EmptyState, ScheduleForm, ScheduleListItem, TranslatePipe],
  template: `
    @if (edited(); as schedule) {
      <div class="card editor">
        <app-schedule-form [schedule]="schedule" (saved)="save($event)" />
        <div class="actions">
          <button type="button" class="button" (click)="edited.set(undefined)">
            {{ 'Cancel' | t }}
          </button>
          <button
            type="submit"
            form="schedule"
            class="button primary"
            data-save
            [disabled]="!form()?.canSubmit()"
          >
            {{ 'Save' | t }}
          </button>
        </div>
      </div>
    } @else {
      <div class="actions">
        <button type="button" class="button primary" (click)="add()">
          {{ 'New scheduled task' | t }}
        </button>
      </div>
      @if (store.schedules().length > 0) {
        <div class="card list">
          @for (schedule of store.schedules(); track schedule.id) {
            <app-schedule-list-item
              [schedule]="schedule"
              (ran)="attempt(store.runNow(schedule.id))"
              (toggled)="attempt(store.setEnabled(schedule.id, !schedule.enabled))"
              (edited)="edited.set(schedule)"
              (removed)="remove(schedule)"
              (opened)="open(schedule.lastTaskId)"
            />
          }
        </div>
      } @else {
        <app-empty-state
          icon="clock"
          title="No scheduled task"
          description="Have an agent start on its own, once or on a regular basis."
        />
      }
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-6);
    }
    .card {
      border: 1px solid var(--color-border);
      border-radius: var(--radius-lg);
      background: var(--color-surface);
    }
    .editor {
      display: flex;
      flex-direction: column;
      gap: var(--space-6);
      padding: var(--space-6);
    }
    .actions {
      display: flex;
      justify-content: flex-end;
      gap: var(--space-3);
    }
    .list {
      padding: 0 var(--space-6);
    }
    .list app-schedule-list-item:last-child {
      border-bottom: none;
    }
  `,
})
export class ScheduleSettings {
  protected readonly store = inject(SchedulesStore);
  private readonly panels = inject(PanelsStore);
  private readonly confirmations = inject(ConfirmationStore);
  private readonly toasts = inject(ToastStore);
  private readonly agents = inject(AgentsStore);
  private readonly projects = inject(ProjectsStore);
  private readonly selection = inject(SelectionStore);
  private readonly tasks = inject(TasksStore);

  protected readonly form = viewChild(ScheduleForm);
  /** The schedule in the form; none shows the list. */
  protected readonly edited = signal<Schedule | undefined>(undefined);

  protected add(): void {
    const project =
      this.projects.find(this.tasks.selectedTask()?.projectId ?? '') ??
      this.projects.projects().find((candidate) => candidate.gitRepository);
    this.edited.set({
      id: '',
      projectId: project?.gitRepository ? project.id : '',
      title: '',
      prompt: '',
      providerIdentifier: this.agents.defaultProvider(),
      contextProfileIdentifier: '',
      recurrence: {
        kind: RecurrenceKind.RecurrenceKindOnce,
        at: null,
        timeOfDay: '',
        weekdays: null,
      },
      enabled: true,
      nextRunAt: null,
      lastRunAt: null,
      lastTaskId: '',
      lastError: '',
      createdAt: new Date().toISOString(),
    });
  }

  protected async save(schedule: Schedule): Promise<void> {
    try {
      await this.store.save(schedule);
      this.edited.set(undefined);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected async remove(schedule: Schedule): Promise<void> {
    const confirmed = await this.confirmations.ask({
      title: 'Delete this scheduled task?',
      message: 'The tasks it already created stay.',
      confirmLabel: 'Delete',
      tone: 'danger',
    });
    if (confirmed) {
      await this.attempt(this.store.remove(schedule.id));
    }
  }

  protected async attempt(action: Promise<void>): Promise<void> {
    try {
      await action;
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected open(taskId: string): void {
    if (!this.tasks.tasks().some((task) => task.id === taskId)) {
      this.toasts.show('This task was deleted.');
      return;
    }
    this.panels.closeBoard();
    this.selection.select(taskId);
    this.panels.settingsOpen.set(false);
  }
}
