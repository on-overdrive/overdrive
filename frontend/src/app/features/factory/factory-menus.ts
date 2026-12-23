import { inject, Injectable } from '@angular/core';
import { Owner, type Link, type Stage } from '@backend/features/workflows';
import type { MenuItem } from '@core/dialogs/context-menu-store';
import { PromptStore } from '@core/dialogs/prompt-store';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { openExternalUrl } from '@core/runtime/external-link';
import { PanelsStore } from '@core/workspace/panels-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { FactoryStore } from './factory-store';
import type { FactoryTask } from './factory-task';
import { NewTasks } from './new-tasks';
import { stageIcon } from './stage-icon';
import { withLink, withNewLink, withoutLink, withoutStage } from './workflow-edits';

/** The menus of a right click in the factory. */
@Injectable({ providedIn: 'root' })
export class FactoryMenus {
  private readonly store = inject(FactoryStore);
  private readonly newTasks = inject(NewTasks);
  private readonly panels = inject(PanelsStore);
  private readonly prompts = inject(PromptStore);
  private readonly reviews = inject(ReviewsStore);
  private readonly selection = inject(SelectionStore);

  forTask(entry: FactoryTask): MenuItem[] {
    const { task } = entry;
    const workflows = this.store.workflows();
    const stages = workflows.find((workflow) => workflow.id === entry.workflowId)?.stages ?? [];
    const others = workflows.filter((workflow) => workflow.id !== entry.workflowId);
    const pullRequest = this.reviews.reviewOf(task.id)?.pullRequest;
    const forUser = entry.owner === Owner.OwnerHuman;
    return [
      {
        label: 'Open the task',
        icon: 'terminal',
        run: () => {
          this.selection.select(task.id);
          this.panels.closeFactory();
        },
      },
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
      {
        label: forUser ? 'Give it to the agent' : 'Take it yourself',
        icon: forUser ? 'agent' : 'user',
        run: () => void this.store.assign(entry, forUser ? Owner.OwnerAgent : Owner.OwnerHuman),
      },
      {},
      this.newTaskItem(),
      {},
      {
        label: 'Delete the worktree…',
        icon: 'trash',
        tone: 'danger',
        run: () => this.selection.openDeletion(task.id),
      },
    ];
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
        run: () => {
          this.store.showStage(stage.id);
          this.store.editing.set(true);
        },
      },
      {
        label: 'Add a stage after it',
        icon: 'plus',
        run: () => {
          this.store.showStage(stage.id);
          this.addStage();
        },
      },
      ...(stage.final ? [] : [this.linkItem(stage)]),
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
      label: 'Condition',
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

  /** Links a stage to others without the pointer; choosing a linked one again removes the link. */
  private linkItem(stage: Stage): MenuItem {
    const { stages, links } = this.store.workflow() ?? {};
    const others = (stages ?? []).filter((other) => other.id !== stage.id);
    return {
      label: 'Link to',
      icon: 'next',
      disabled: others.length === 0,
      items: others.map((other) => {
        const ends = { fromStageId: stage.id, toStageId: other.id };
        const linked = (links ?? []).some(
          (link) => link.fromStageId === stage.id && link.toStageId === other.id,
        );
        return {
          label: other.name,
          icon: linked ? ('check' as const) : stageIcon(other.icon),
          run: () =>
            void this.store.edit((workflow) =>
              linked ? withoutLink(workflow, ends) : withNewLink(workflow, stage.id, other.id),
            ),
        };
      }),
    };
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
        run: () => this.store.editing.set(!editing),
      },
      { label: 'Show the whole graph', icon: 'factory', run: recenter },
    ];
  }

  private addStage(): void {
    this.store.editing.set(true);
    void this.store.addStage();
  }

  /** Creates a task, in the stage when one is given; the project is chosen when there are several. */
  private newTaskItem(stage?: Stage): MenuItem {
    const projects = this.newTasks.projects();
    return {
      label: stage ? 'New task here' : 'New task',
      icon: 'plus',
      disabled: projects.length === 0,
      ...(projects.length > 1
        ? {
            items: projects.map((project) => ({
              label: project.name,
              icon: 'folder' as const,
              run: () => this.newTasks.start(project.id, stage),
            })),
          }
        : { run: () => this.newTasks.start(projects[0].id, stage) }),
    };
  }
}
