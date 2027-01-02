import { Component, computed, inject, input, signal, type TemplateRef } from '@angular/core';
import { exactTime } from '@shared/exact-time';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { timeSince } from '@shared/time-since';
import { FactoryHistoryDetails } from '../factory-history-details/factory-history-details';
import type { FactoryHistoryLine } from '../factory-history-lines';
import { FactoryStore } from '../factory-store';
import { HistoryNames } from '../history-names';

/** What happened to a task, once or several times in a row, and its details under it. */
@Component({
  selector: 'tbody[app-factory-history-line]',
  imports: [FactoryHistoryDetails, Icon, TranslatePipe],
  templateUrl: './factory-history-line.html',
  styleUrl: './factory-history-line.css',
  host: { '[class.shown]': 'chosen()', '[class.unfolded]': 'open() && line().detailed' },
})
export class FactoryHistoryLineRow {
  private readonly factory = inject(FactoryStore);
  private readonly names = inject(HistoryNames);
  private readonly i18n = inject(I18nStore);

  readonly line = input.required<FactoryHistoryLine>();
  /** Whether the line names its task, unless they are all of the same one. */
  readonly taskShown = input(true);
  /** Whether it names its workflow too. */
  readonly workflowShown = input(false);
  readonly textTemplate = input<TemplateRef<{ $implicit: string }>>();

  protected readonly open = signal(false);
  protected readonly since = computed(() => timeSince(this.line().at, this.i18n.language()));
  protected readonly when = computed(() => exactTime(this.line().at, this.i18n.language()));
  protected readonly title = computed(() => this.names.title(this.line().taskId));
  protected readonly deleted = computed(() => !this.names.exists(this.line().taskId));
  protected readonly what = computed(() => {
    const { text, values } = this.line().what;
    return this.i18n.t(text, values);
  });
  /** The task in the factory, where its details are. */
  protected readonly entry = computed(() => this.factory.entryOf(this.line().taskId));
  /** Whether the details of the task show beside, among other tasks. */
  protected readonly chosen = computed(
    () => this.taskShown() && this.factory.selected()?.task.id === this.line().taskId,
  );
  /** Its project, its workflow when several show, and whether the factory has it. */
  protected readonly place = computed(() => {
    const { taskId, workflowId } = this.line();
    return [
      this.names.project(taskId),
      this.workflowShown() && this.names.workflow(workflowId),
      this.names.absence(taskId),
    ]
      .filter(Boolean)
      .join(' · ');
  });
  protected readonly agent = computed(() => this.names.agent(this.line().agent));

  protected showTask(): void {
    const entry = this.entry();
    if (entry) {
      this.factory.showTask(entry);
    }
  }
}
