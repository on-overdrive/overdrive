import { Component, computed, inject, input, linkedSignal, output } from '@angular/core';
import { RecurrenceKind, type Schedule } from '@backend/features/schedules';
import { AgentsStore } from '@core/workspace/agents-store';
import { ContextProfilesStore } from '@core/workspace/context-profiles-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control/segmented-control';
import { SelectMenu } from '@shared/select-menu/select-menu';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { localFieldValue, WEEKDAYS, weekdayName } from '../schedule-times';

const KIND_OPTIONS: SegmentOption<RecurrenceKind>[] = [
  { value: RecurrenceKind.RecurrenceKindOnce, label: 'Once' },
  { value: RecurrenceKind.RecurrenceKindHourly, label: 'Every few hours' },
  { value: RecurrenceKind.RecurrenceKindDaily, label: 'Every day' },
  { value: RecurrenceKind.RecurrenceKindWeekly, label: 'Every week' },
];
const DEFAULT_TIME_OF_DAY = '09:00';
/** The hours between two runs: they divide a day, as the backend requires. */
const HOUR_INTERVALS = [1, 2, 3, 4, 6, 8, 12];

/**
 * The fields of a scheduled task, new or edited. Its dialog holds the submit
 * button, bound to the form by its "schedule" identifier.
 */
@Component({
  selector: 'app-schedule-form',
  imports: [SegmentedControl, SelectMenu, TranslatePipe],
  templateUrl: './schedule-form.html',
  styleUrl: './schedule-form.css',
})
export class ScheduleForm {
  readonly schedule = input.required<Schedule>();
  readonly saved = output<Schedule>();

  private readonly agents = inject(AgentsStore);
  private readonly profiles = inject(ContextProfilesStore);
  private readonly projects = inject(ProjectsStore);
  private readonly i18n = inject(I18nStore);

  protected readonly kindOptions = KIND_OPTIONS;
  protected readonly title = linkedSignal(() => this.schedule().title);
  protected readonly prompt = linkedSignal(() => this.schedule().prompt);
  protected readonly projectId = linkedSignal(() => this.schedule().projectId);
  protected readonly providerIdentifier = linkedSignal(() => this.schedule().providerIdentifier);
  protected readonly profileIdentifier = linkedSignal(
    () => this.schedule().contextProfileIdentifier,
  );
  protected readonly kind = linkedSignal(() => this.schedule().recurrence.kind);
  protected readonly date = linkedSignal(() => localFieldValue(this.schedule().recurrence.at));
  protected readonly timeOfDay = linkedSignal(
    () => this.schedule().recurrence.timeOfDay || DEFAULT_TIME_OF_DAY,
  );
  protected readonly weekdays = linkedSignal(() => this.schedule().recurrence.weekdays ?? []);
  protected readonly everyHours = linkedSignal(() =>
    String(this.schedule().recurrence.everyHours || 1),
  );
  protected readonly intervalOptions = computed(() =>
    HOUR_INTERVALS.map((hours) => ({
      value: String(hours),
      label: this.i18n.t(hours === 1 ? 'every hour' : 'every {count} hours', { count: hours }),
    })),
  );

  protected readonly projectOptions = computed(() =>
    this.projects
      .projects()
      .filter((project) => project.gitRepository)
      .map((project) => ({ value: project.id, label: project.name })),
  );
  /** The usable agents, and the one of the schedule even when turned off since. */
  protected readonly agentOptions = computed(() =>
    this.agents
      .installed()
      .filter(
        (provider) =>
          provider.supportsPrompt &&
          (!provider.disabled || provider.identifier === this.schedule().providerIdentifier),
      )
      .map((provider) => ({ value: provider.identifier, label: provider.displayName })),
  );
  protected readonly profileOptions = computed(() => [
    { value: '', label: this.i18n.t('No profile') },
    ...this.profiles
      .profiles()
      .map((profile) => ({ value: profile.identifier, label: profile.name })),
  ]);
  protected readonly days = computed(() =>
    WEEKDAYS.map((day) => ({ day, name: weekdayName(day, this.i18n.language()) })),
  );

  readonly canSubmit = computed(
    () =>
      this.title().trim() !== '' &&
      this.prompt().trim() !== '' &&
      this.projectId() !== '' &&
      this.agentOptions().some((option) => option.value === this.providerIdentifier()) &&
      (this.kind() !== RecurrenceKind.RecurrenceKindOnce || this.date() !== '') &&
      (this.kind() !== RecurrenceKind.RecurrenceKindWeekly || this.weekdays().length > 0),
  );

  protected readonly once = RecurrenceKind.RecurrenceKindOnce;
  protected readonly weekly = RecurrenceKind.RecurrenceKindWeekly;
  protected readonly hourly = RecurrenceKind.RecurrenceKindHourly;

  protected toggleDay(day: number): void {
    this.weekdays.update((days) =>
      days.includes(day) ? days.filter((chosen) => chosen !== day) : [...days, day],
    );
  }

  protected submit(): void {
    if (!this.canSubmit()) {
      return;
    }
    const once = this.kind() === RecurrenceKind.RecurrenceKindOnce;
    this.saved.emit({
      ...this.schedule(),
      title: this.title(),
      prompt: this.prompt(),
      projectId: this.projectId(),
      providerIdentifier: this.providerIdentifier(),
      contextProfileIdentifier: this.profileIdentifier(),
      recurrence: {
        kind: this.kind(),
        at: once ? new Date(this.date()).toISOString() : null,
        timeOfDay: once ? '' : this.timeOfDay(),
        weekdays: this.kind() === RecurrenceKind.RecurrenceKindWeekly ? this.weekdays() : null,
        everyHours:
          this.kind() === RecurrenceKind.RecurrenceKindHourly ? Number(this.everyHours()) : 0,
      },
    });
  }
}
