import { Component, computed, effect, inject, input } from '@angular/core';
import type { Task } from '@backend/domain';
import { AgentStatusesStore } from '@core/workspace/agent-statuses-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { LayoutTree } from '@features/layout/layout-tree/layout-tree';
import { LayoutsStore } from '@features/layout/layouts-store';
import { activeTab } from '@features/layout/tab-operations';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { ProjectRunStore } from '@features/project-run/project-run-store';
import { FileTabView } from '@features/file-editor/file-tab-view/file-tab-view';
import { EmptyState } from '@shared/empty-state/empty-state';
import { KeyboardHint } from '@shared/keyboard-hint/keyboard-hint';
import { BlockedWorktreeBanner } from './blocked-worktree-banner/blocked-worktree-banner';
import { CreationProgress } from './creation-progress/creation-progress';
import { MissingWorktreeBanner } from './missing-worktree-banner/missing-worktree-banner';
import { TaskActions } from './task-actions/task-actions';
import { WorkspaceTabs } from './workspace-tabs/workspace-tabs';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The selected workspace: its tabs, its controls and the panes of the tab on screen. */
@Component({
  selector: 'app-task-view',
  imports: [
    TranslatePipe,
    TaskActions,
    CreationProgress,
    BlockedWorktreeBanner,
    MissingWorktreeBanner,
    WorkspaceTabs,
    LayoutTree,
    FileTabView,
    EmptyState,
    KeyboardHint,
  ],
  templateUrl: './task-view.html',
  styleUrl: './task-view.css',
})
export class TaskView {
  readonly task = input.required<Task>();
  private readonly layouts = inject(LayoutsStore);
  private readonly tasks = inject(TasksStore);
  private readonly agentStatuses = inject(AgentStatusesStore);
  protected readonly actions = inject(WorkspaceActions);
  protected readonly projectRuns = inject(ProjectRunStore);

  protected readonly root = computed(() => {
    this.layouts.layouts();
    return this.layouts.activeRoot(this.task().id);
  });
  protected readonly filePath = computed(() => {
    const layout = this.layouts.layouts()[this.task().id];
    return layout ? activeTab(layout)?.filePath : undefined;
  });
  protected readonly progress = computed(() => {
    const progress = this.tasks.progress()[this.task().id];
    return progress && progress.step !== 'ready' ? progress : undefined;
  });

  constructor() {
    effect(() => {
      void this.layouts.load(this.task().id);
      void this.agentStatuses.load(this.task().id);
    });
  }
}
