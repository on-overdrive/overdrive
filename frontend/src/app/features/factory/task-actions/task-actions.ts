import { Component, computed, inject, input } from '@angular/core';
import type { PullRequest } from '@backend/features/reviews';
import type { Stage } from '@backend/features/workflows';
import { ContextMenuStore, type MenuItem } from '@core/dialogs/context-menu-store';
import { openExternalUrl } from '@core/runtime/external-link';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { FactoryMenus } from '../factory-menus';
import { FactoryStore } from '../factory-store';
import type { FactoryTask } from '../factory-task';
import { stageIcon } from '../stage-icon';
import { nextStages, type NextStage } from '../stage-paths';
import type { MainAction } from '../task-situation';
import { TestReturns } from '../test-returns';

/** What to know before moving a task to a stage. */
interface Remark {
  text: string;
  failing?: boolean;
}

/** What can be done with a task: the main action first, and where it can go last. */
@Component({
  selector: 'app-task-actions',
  imports: [Icon, TranslatePipe],
  templateUrl: './task-actions.html',
  styleUrl: './task-actions.css',
})
export class TaskActions {
  protected readonly menus = inject(FactoryMenus);
  protected readonly returns = inject(TestReturns);
  private readonly store = inject(FactoryStore);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly i18n = inject(I18nStore);

  readonly entry = input.required<FactoryTask>();
  readonly main = input<MainAction>();
  /** Whether the state of the task already shows its pull request to merge. */
  readonly mergedAbove = input(false);
  readonly pullRequest = input<PullRequest>();
  /** The stage whose agent fixes the cases that fail. */
  readonly returnsTo = input<Stage>();
  /** The stages an approval leads to. */
  readonly onward = input.required<readonly NextStage[]>();

  /** The stages that may follow, beside the one of the main action. */
  private readonly stages = computed(() => {
    const { stage } = this.entry();
    const onward = this.onward().map((next) => next.stage.id);
    return nextStages(this.store.workflow(), stage.id)
      .filter((next) => this.main() !== 'move' || !onward.includes(next.stage.id))
      .map((next) => ({ ...next, remarks: this.remarksOn(next, onward.includes(next.stage.id)) }));
  });
  private readonly workflows = computed(() =>
    this.store.workflows().filter((workflow) => workflow.id !== this.entry().workflowId),
  );
  protected readonly destinations = computed<MenuItem[]>(() => [
    ...this.stages().map(({ stage, remarks }) => ({
      label: stage.name,
      icon: stageIcon(stage.icon),
      hint: remarks.map(({ text }) => text).join(' · '),
      run: () => this.moveTo(stage),
    })),
    ...(this.stages().length > 0 && this.workflows().length > 0 ? [{}] : []),
    ...this.workflows().map((workflow) => ({
      label: workflow.name,
      icon: stageIcon(workflow.icon),
      hint: 'Workflow',
      run: () => void this.store.changeWorkflow(this.entry(), workflow),
    })),
  ]);
  /** The stage to go to when there is no choice: a button is enough. */
  protected readonly onlyStage = computed(() =>
    this.destinations().length === 1 ? this.stages()[0] : undefined,
  );

  protected moveTo(stage: Stage): void {
    void this.store.moveTask(this.entry(), stage.id);
  }

  protected chooseDestination(event: MouseEvent): void {
    this.contextMenu.openBelow(event, this.destinations());
  }

  protected openPullRequest(): void {
    void openExternalUrl(this.pullRequest()?.url ?? '');
  }

  /** The condition to go there and, for an approval, the cases it leaves behind. */
  private remarksOn({ condition }: NextStage, approves: boolean): Remark[] {
    const { total = 0, checked = 0, failed = 0 } = (approves && this.entry().tests) || {};
    return [
      { text: condition },
      // Moving on without them stays possible, but is seen.
      {
        text:
          total > checked ? this.i18n.t('Not checked: {count}', { count: total - checked }) : '',
      },
      {
        text: failed > 0 ? this.i18n.t('Failing: {count}', { count: failed }) : '',
        failing: true,
      },
    ].filter(({ text }) => text);
  }
}
