import { inject, Injectable } from '@angular/core';
import { Clipboard } from '@wailsio/runtime';
import { Owner, type Link, type Stage } from '@backend/features/workflows';
import type { MenuItem } from '@core/dialogs/context-menu-store';
import { PromptStore } from '@core/dialogs/prompt-store';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { ToastStore } from '@core/notifications/toast-store';
import { openExternalUrl } from '@core/runtime/external-link';
import { OpenFolderMenu } from '@core/workspace/open-folder-menu';
import { PanelsStore } from '@core/workspace/panels-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { AGENT_CONVERSATIONS } from './agent-conversations';
import { FactoryHistoryStore } from './factory-history-store';
import { FactoryStore } from './factory-store';
import type { FactoryTask } from './factory-task';
import { NewTasks } from './new-tasks';
import { TaskChanges } from './task-changes';
import { TaskDescriptions } from './task-descriptions';
import { TaskDestinations } from './task-destinations';
import type { NextAction } from './task-situation';
import { withLink, withoutLink, withoutStage } from './workflow-edits';

/** What the details of a task show already, which their menu leaves out. */
export interface ShownDetails {
  action?: NextAction;
  /** The stage their button moves the task to. */
  stageId?: string;
  rename: () => void;
}

/** The menus of the tasks, the stages and the graph of the factory. */
@Injectable({ providedIn: 'root' })
export class FactoryMenus {
  private readonly store = inject(FactoryStore);
  private readonly history = inject(FactoryHistoryStore);
  private readonly changes = inject(TaskChanges);
  private readonly newTasks = inject(NewTasks);
  private readonly descriptions = inject(TaskDescriptions);
  private readonly destinations = inject(TaskDestinations);
  private readonly folders = inject(OpenFolderMenu);
  private readonly conversations = inject(AGENT_CONVERSATIONS);
  private readonly panels = inject(PanelsStore);
  private readonly prompts = inject(PromptStore);
  private readonly reviews = inject(ReviewsStore);
  private readonly selection = inject(SelectionStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);

  forTask(entry: FactoryTask): MenuItem[] {
    return [
      this.openItem(entry),
      this.reviewItem(entry),
      ...this.pullRequestItems(entry),
      this.historyItem(entry),
      {},
      ...this.destinations.itemsFor(entry),
      this.handOverItem(entry),
      {},
      this.newTaskItem(),
      ...this.removalsOf(entry),
    ];
  }

  /** What can be done with a task beside what its details show. */
  forDetails(entry: FactoryTask, shown: ShownDetails): MenuItem[] {
    const { branch, worktreePath } = entry.task;
    return [
      { label: 'Rename', icon: 'edit', run: shown.rename },
      {
        label: this.descriptions.written() ? 'Edit the description' : 'Add a description',
        icon: 'file',
        run: () => this.descriptions.editing.set(true),
      },
      {},
      ...(shown.action === 'review' ? [] : [this.reviewShownItem(entry)]),
      ...(shown.action === 'merge' ? [] : this.pullRequestItems(entry)),
      this.historyItem(entry),
      {
        label: 'Copy the name of the branch',
        icon: 'branch',
        disabled: !branch,
        run: () => void this.copy(branch),
      },
      ...(worktreePath
        ? [
            {
              label: 'Open the folder',
              icon: 'folder' as const,
              items: this.folders.itemsFor(worktreePath),
            },
            {
              label: 'Copy the path',
              icon: 'copy' as const,
              run: () => void this.copy(worktreePath),
            },
          ]
        : []),
      {},
      ...(entry.hold && shown.action !== 'continue'
        ? [
            {
              label: 'Have the agent go on',
              icon: 'play' as const,
              run: () => void this.store.resume(entry),
            },
          ]
        : []),
      ...this.destinations.itemsFor(entry, shown.stageId),
      this.handOverItem(entry),
      {},
      ...this.removalsOf(entry),
    ];
  }

  private openItem(entry: FactoryTask): MenuItem {
    return {
      label: 'Open the task',
      icon: 'terminal',
      run: () => this.conversations.open(entry.task.id),
    };
  }

  private reviewItem(entry: FactoryTask): MenuItem {
    return {
      label: 'Review the changes',
      icon: 'diff',
      disabled: !entry.task.worktreePath,
      run: () => void this.review(entry),
    };
  }

  /** The details follow the changes of their task, so the menu can tell that there is none. */
  private reviewShownItem(entry: FactoryTask): MenuItem {
    const item = this.reviewItem(entry);
    return this.changes.of(entry.task.id) === false
      ? { ...item, disabled: true, hint: this.i18n.t('No change yet') }
      : item;
  }

  private historyItem({ task }: FactoryTask): MenuItem {
    return { label: 'History', icon: 'history', run: () => this.history.showTask(task.id) };
  }

  private pullRequestItems({ task }: FactoryTask): MenuItem[] {
    const pullRequest = this.reviews.reviewOf(task.id)?.pullRequest;
    return pullRequest
      ? [
          {
            label: 'Open the pull request',
            icon: 'pullRequest',
            hint: `#${pullRequest.number}`,
            run: () => void openExternalUrl(pullRequest.url),
          },
        ]
      : [];
  }

  /** Gives a task to its agent, or takes it. */
  private handOverItem(entry: FactoryTask): MenuItem {
    const forUser = entry.owner === Owner.OwnerHuman;
    return {
      label: forUser ? 'Give it to the agent' : 'Take it yourself',
      icon: forUser ? 'agent' : 'user',
      run: () => void this.store.assign(entry, forUser ? Owner.OwnerAgent : Owner.OwnerHuman),
    };
  }

  private removalsOf(entry: FactoryTask): MenuItem[] {
    return [
      {
        label: 'Remove from the factory',
        icon: 'close',
        run: () => void this.store.removeTask(entry),
      },
      {
        label: 'Delete the worktree…',
        icon: 'trash',
        tone: 'danger',
        run: () => this.selection.openDeletion(entry.task.id),
      },
    ];
  }

  private async copy(text: string): Promise<void> {
    try {
      await Clipboard.SetText(text);
      this.toasts.show('Copied', 'success');
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  /** Opens the review of the changes of a task, which leads back to the factory. */
  async review({ task }: FactoryTask): Promise<void> {
    if (!(await this.changes.read(task))) {
      this.toasts.show('This branch has no change to review yet');
      return;
    }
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
