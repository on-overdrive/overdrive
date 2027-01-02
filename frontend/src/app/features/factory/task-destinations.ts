import { inject, Injectable } from '@angular/core';
import type { MenuItem } from '@core/dialogs/context-menu-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { FactoryStore } from './factory-store';
import type { FactoryTask } from './factory-task';
import { stageIcon } from './stage-icon';
import { approvedStages, nextStages } from './stage-paths';

/** Where a task can go, with what to know before. */
@Injectable({ providedIn: 'root' })
export class TaskDestinations {
  private readonly store = inject(FactoryStore);
  private readonly i18n = inject(I18nStore);

  /** The other stages of its workflow, but one that shows elsewhere, and the other workflows. */
  itemsFor(entry: FactoryTask, shownStageId = ''): MenuItem[] {
    const workflows = this.store.workflows();
    const stages = (this.workflowOf(entry)?.stages ?? []).filter(
      ({ id }) => id !== entry.stage.id && id !== shownStageId,
    );
    const others = workflows.filter((workflow) => workflow.id !== entry.workflowId);
    return [
      {
        label: 'Move to',
        icon: 'next',
        disabled: stages.length === 0,
        items: stages.map((stage) => ({
          label: stage.name,
          icon: stageIcon(stage.icon),
          hint: this.remarksOn(entry, stage.id),
          run: () => void this.store.moveTask(entry, stage.id),
        })),
      },
      ...(others.length > 0
        ? [
            {
              label: 'Move to the workflow',
              icon: 'factory' as const,
              items: others.map((workflow) => ({
                label: workflow.name,
                icon: stageIcon(workflow.icon),
                run: () => void this.store.changeWorkflow(entry, workflow),
              })),
            },
          ]
        : []),
    ];
  }

  /**
   * The condition to go to a stage and, for an approval, the cases it leaves
   * behind: moving on without them stays possible, but is seen.
   */
  private remarksOn(entry: FactoryTask, stageId: string): string {
    const workflow = this.workflowOf(entry);
    const link = nextStages(workflow, entry.stage.id).find(({ stage }) => stage.id === stageId);
    const approves = approvedStages(workflow, entry.stage.id).some(
      ({ stage }) => stage.id === stageId,
    );
    const { total = 0, checked = 0, failed = 0 } = (approves && entry.tests) || {};
    return [
      link?.condition,
      total > checked && this.i18n.t('Not checked: {count}', { count: total - checked }),
      failed > 0 && this.i18n.t('Failing: {count}', { count: failed }),
    ]
      .filter(Boolean)
      .join(' · ');
  }

  private workflowOf(entry: FactoryTask) {
    return this.store.workflows().find(({ id }) => id === entry.workflowId);
  }
}
