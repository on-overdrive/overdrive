import { Component, computed, inject, input, output } from '@angular/core';
import type { Schedule } from '@backend/features/schedules';
import { readFailure } from '@core/runtime/failure';
import { ProjectsStore } from '@core/workspace/projects-store';
import { AgentIcon } from '@shared/agent-icon';
import { IconButton } from '@shared/icon-button';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { describeRecurrence, momentLabel } from './schedule-times';

/** One scheduled task: when it runs, how its last run went, and its actions. */
@Component({
  selector: 'app-schedule-list-item',
  imports: [AgentIcon, IconButton, TranslatePipe],
  template: `
    <app-agent-icon [provider]="schedule().providerIdentifier" [size]="16" />
    <div class="text">
      <strong>{{ schedule().title }}</strong>
      <span>{{ projectName() }} · {{ recurrence().text | t: recurrence().values }}</span>
      <span>
        @if (schedule().nextRunAt; as next) {
          {{ 'Next run: {date}' | t: { date: moment(next) } }}
        } @else {
          {{ 'Paused' | t }}
        }
      </span>
      @if (schedule().lastError) {
        <span class="error">{{ 'Last run failed: {error}' | t: { error: failure() } }}</span>
      } @else if (schedule().lastRunAt; as last) {
        <button type="button" class="link" (click)="opened.emit()">
          {{ 'Last run: {date}' | t: { date: moment(last) } }}
        </button>
      }
    </div>
    <app-icon-button icon="play" label="Run now" (pressed)="ran.emit()" />
    <app-icon-button
      [icon]="schedule().enabled ? 'stop' : 'resume'"
      [label]="schedule().enabled ? 'Pause' : 'Resume'"
      (pressed)="toggled.emit()"
    />
    <app-icon-button icon="edit" label="Edit" (pressed)="edited.emit()" />
    <app-icon-button icon="trash" label="Delete" (pressed)="removed.emit()" />
  `,
  styles: `
    :host {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      padding: var(--space-4) 0;
      border-bottom: 1px solid var(--color-border);
    }
    .text {
      display: flex;
      flex: 1;
      flex-direction: column;
      align-items: flex-start;
      min-width: 0;
      color: var(--color-text-muted);
      font-size: var(--text-sm);
    }
    strong {
      color: var(--color-text-strong);
    }
    .error {
      color: var(--color-danger);
    }
  `,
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
