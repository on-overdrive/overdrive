import { Component, computed, effect, inject, input } from '@angular/core';
import type { Task } from '@backend/domain';
import { AgentStatusesStore } from '@core/workspace/agent-statuses-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { LayoutTree } from '@features/layout/layout-tree';
import { LayoutsStore } from '@features/layout/layouts-store';
import { activeTab } from '@features/layout/tab-operations';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { ProjectRunStore } from '@features/project-run/project-run-store';
import { FileTabView } from '@features/file-editor/file-tab-view';
import { EmptyState } from '@shared/empty-state';
import { KeyboardHint } from '@shared/keyboard-hint';
import { BlockedWorktreeBanner } from './blocked-worktree-banner';
import { CreationProgress } from './creation-progress';
import { MissingWorktreeBanner } from './missing-worktree-banner';
import { TaskActions } from './task-actions';
import { WorkspaceTabs } from './workspace-tabs';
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
  template: `
    @if (progress(); as progress) {
      <app-creation-progress [progress]="progress" />
    } @else {
      <app-missing-worktree-banner [task]="task()" />
    }
    <app-blocked-worktree-banner [task]="task()" />
    <app-workspace-tabs [task]="task()">
      <app-task-actions [task]="task()" />
    </app-workspace-tabs>
    <div class="layout">
      @if (filePath(); as filePath) {
        <!-- One view for each file, so the editor never shows another file's text. -->
        @for (key of [task().id + ':' + filePath]; track key) {
          <app-file-tab-view [task]="task()" [filePath]="filePath" />
        }
      } @else if (root(); as root) {
        <app-layout-tree [task]="task()" [node]="root" />
      } @else {
        <app-empty-state
          class="panel"
          icon="terminal"
          title="No tab open"
          description="Open a terminal, start an agent or run the project in this workspace"
        >
          <div class="actions">
            @if (task().worktreePath) {
              <button type="button" class="button" (click)="projectRuns.run(task())">
                {{ 'Run the project' | t }}
              </button>
            }
            <button type="button" class="button" (click)="actions.newTerminal(task())">
              {{ 'New terminal' | t }} <app-keyboard-hint shortcut="Mod+T" />
            </button>
            <button type="button" class="button primary" (click)="actions.newAgent(task())">
              {{ 'New agent' | t }} <app-keyboard-hint shortcut="Mod+N" />
            </button>
          </div>
        </app-empty-state>
      }
    </div>
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      min-width: 0;
      min-height: 0;
      height: 100%;
    }
    /* A pane in full screen covers it. */
    .layout {
      position: relative;
      display: flex;
      flex: 1;
      min-height: 0;
      padding: 0 var(--space-3) var(--space-3);
    }
    /* Without tabs, the message sits on a surface like the terminals. */
    .panel {
      border: 1px solid var(--color-border);
      border-radius: var(--radius-lg);
      background: var(--color-surface);
    }
    .actions {
      display: flex;
      gap: var(--space-4);
    }
  `,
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
