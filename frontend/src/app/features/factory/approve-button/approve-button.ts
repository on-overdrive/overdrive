import { Component, computed, inject, input } from '@angular/core';
import { Owner } from '@backend/features/workflows';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { type FactoryTask } from '../factory-task';
import { approvedStages, type NextStage } from '../stage-paths';
import { FactoryStore } from '../factory-store';

/**
 * Approves the changes of a task under review: the task leaves the stage of the
 * user for the next one. Shows nothing for a task that is not theirs to approve.
 */
@Component({
  selector: 'app-approve-button',
  imports: [TranslatePipe, Icon],
  templateUrl: './approve-button.html',
})
export class ApproveButton {
  private readonly store = inject(FactoryStore);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly panels = inject(PanelsStore);
  private readonly i18n = inject(I18nStore);

  readonly taskId = input.required<string>();
  /** Whether comments wait to be sent: the user asks for changes, rather than approves. */
  readonly commented = input(false);

  private readonly entry = computed(() => {
    const entry = this.store.entryOf(this.taskId());
    return entry?.owner === Owner.OwnerHuman && !entry.stage.final ? entry : undefined;
  });
  protected readonly stages = computed(() => {
    const entry = this.entry();
    const workflow = this.store.workflows().find(({ id }) => id === entry?.workflowId);
    return entry ? approvedStages(workflow, entry.stage.id) : [];
  });
  protected readonly hint = computed(() => {
    if (this.commented()) {
      return this.i18n.t('Send or remove your comments first');
    }
    const [next, other] = this.stages();
    return [
      next && !other ? this.i18n.t('Moves the task to {stage}', { stage: next.stage.name }) : '',
      this.unfinished(),
    ]
      .filter(Boolean)
      .join(' · ');
  });

  /** The cases the user did not check, and those that fail; empty when all pass. */
  protected readonly unfinished = computed(() => {
    const { total = 0, checked = 0, failed = 0 } = this.entry()?.tests ?? {};
    return [
      total > checked ? this.i18n.t('Not checked: {count}', { count: total - checked }) : '',
      failed > 0 ? this.i18n.t('Failing: {count}', { count: failed }) : '',
    ]
      .filter(Boolean)
      .join(' · ');
  });

  protected approve(event: MouseEvent): void {
    const entry = this.entry();
    const [next, other] = this.stages();
    if (!entry || !next) {
      return;
    }
    if (!other) {
      this.moveOn(entry, next);
      return;
    }
    this.contextMenu.openBelow(
      event,
      this.stages().map((choice) => ({
        label: choice.stage.name,
        hint: choice.condition,
        icon: 'next',
        run: () => this.moveOn(entry, choice),
      })),
    );
  }

  private moveOn(entry: FactoryTask, { stage }: NextStage): void {
    this.panels.closeReview();
    void this.store.moveTask(entry, stage.id);
  }
}
