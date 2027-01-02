import { inject, Injectable } from '@angular/core';
import { Owner, type Link, type Stage } from '@backend/features/workflows';
import type { MenuItem } from '@core/dialogs/context-menu-store';
import { PromptStore } from '@core/dialogs/prompt-store';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { openExternalUrl } from '@core/runtime/external-link';
import { PanelsStore } from '@core/workspace/panels-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { FactoryStore } from './factory-store';
import type { FactoryTask } from './factory-task';
import { NewTasks } from './new-tasks';
import { stageIcon } from './stage-icon';
import { withLink, withoutLink, withoutStage } from './workflow-edits';

/** The menus of a right click in the factory. */
@Injectable({ providedIn: 'root' })
export class FactoryMenus {
  private readonly store = inject(FactoryStore);
  private readonly newTasks = inject(NewTasks);
  private readonly panels = inject(PanelsStore);
  private readonly prompts = inject(PromptStore);
  private readonly reviews = inject(ReviewsStore);
  private readonly selection = inject(SelectionStore);
  private readonly i18n = inject(I18nStore);

  forTask(entry: FactoryTask): MenuItem[] {
    const { task } = entry;
    const workflows = this.store.workflows();
    const stages = workflows.find((workflow) => workflow.id === entry.workflowId)?.stages ?? [];
    const others = workflows.filter((workflow) => workflow.id !== entry.workflowId);
    const pullRequest = this.reviews.reviewOf(task.id)?.pullRequest;
    const [handOver, ...removals] = this.rareFor(entry);
    return [
      { label: 'Open the task', icon: 'terminal', run: () => this.open(entry) },
      {
        label: 'Review the changes',
        icon: 'diff',
        disabled: !task.worktreePath,
        run: () => this.review(entry),
      },
      ...(pullRequest
        ? [
            {
              label: 'Open the pull request',
              icon: 'pullRequest' as const,
              hint: `#${pullRequest.number}`,
              run: () => void openExternalUrl(pullRequest.url),
            },
          ]
        : []),
      {},
      {
        label: 'Move to',
        icon: 'next',
        disabled: stages.length < 2,
        items: stages
          .filter((stage) => stage.id !== entry.stage.id)
          .map((stage) => ({
            label: stage.name,
            icon: stageIcon(stage.icon),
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
      handOver,
      {},
      this.newTaskItem(),
      ...removals,
    ];
  }

  /** What is rarely done with a task, first of all giving it to its agent or taking it. */
  rareFor(entry: FactoryTask): MenuItem[] {
    const { task } = entry;
    const forUser = entry.owner === Owner.OwnerHuman;
    return [
      {
        label: forUser ? 'Give it to the agent' : 'Take it yourself',
        icon: forUser ? 'agent' : 'user',
        run: () => void this.store.assign(entry, forUser ? Owner.OwnerAgent : Owner.OwnerHuman),
      },
      {},
      {
        label: 'Remove from the factory',
        icon: 'close',
        run: () => void this.store.removeTask(entry),
      },
      {
        label: 'Delete the worktree…',
        icon: 'trash',
        tone: 'danger',
        run: () => this.selection.openDeletion(task.id),
      },
    ];
  }

  /** Leaves the factory for the terminal of a task. */
  open({ task }: FactoryTask): void {
    this.selection.select(task.id);
    this.panels.closeFactory();
  }

  /** Opens the review of the changes of a task, which leads back to the factory. */
  review({ task }: FactoryTask): void {
    this.selection.selectBehind(task.id);
    this.panels.openReview();
  }

  forStage(stage: Stage): MenuItem[] {
    const alone = (this.store.workflow()?.stages ?? []).length < 2;
    return [
      this.newTaskItem(stage),
      {},
      {
        label: 'Edit the stage',
        icon: 'edit',
        run: () => this.store.editStage(stage.id),
      },
      {},
      {
        label: 'Remove the stage',
        icon: 'trash',
        tone: 'danger',
        disabled: alone,
        run: () => void this.store.edit((workflow) => withoutStage(workflow, stage.id)),
      },
    ];
  }

  forLink(link: Link): MenuItem[] {
    return [
      {
        label: link.condition ? 'Change the condition' : 'Add a condition',
        icon: 'edit',
        run: () => void this.askCondition(link),
      },
      ...(link.condition
        ? [
            {
              label: 'Remove the condition',
              icon: 'discard' as const,
              run: () => this.setCondition(link, ''),
            },
          ]
        : []),
      {},
      {
        label: 'Remove the link',
        icon: 'trash',
        tone: 'danger',
        run: () => void this.store.edit((workflow) => withoutLink(workflow, link)),
      },
    ];
  }

  private async askCondition(link: Link): Promise<void> {
    const condition = await this.prompts.ask({
      title: 'When to follow this link?',
      label: 'Go there when',
      placeholder: this.i18n.t('e.g. the tests pass'),
      initialValue: link.condition,
      confirmLabel: 'Save',
    });
    if (condition) {
      this.setCondition(link, condition);
    }
  }

  private setCondition(link: Link, condition: string): void {
    void this.store.edit((workflow) => withLink(workflow, { ...link, condition }));
  }

  forGraph(recenter: () => void): MenuItem[] {
    const editing = this.store.editing();
    return [
      this.newTaskItem(),
      {},
      { label: 'Add a stage', icon: 'plus', run: () => this.addStage() },
      {
        label: editing ? 'Finish editing' : 'Edit the workflow',
        icon: editing ? 'check' : 'edit',
        run: () => (editing ? this.store.finishEditing() : this.store.startEditing()),
      },
      { label: 'Show the whole graph', icon: 'factory', run: recenter },
    ];
  }

  private addStage(): void {
    this.store.startEditing();
    void this.store.addStage();
  }

  /** Creates a task, in the stage when one is given. */
  private newTaskItem(stage?: Stage): MenuItem {
    return {
      label: stage ? 'New task here' : 'New task',
      icon: 'plus',
      disabled: this.newTasks.projects().length === 0,
      run: () => this.newTasks.startAnywhere(stage),
    };
  }
}
