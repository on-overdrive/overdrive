import { Component, inject } from '@angular/core';
import { TaskStatus, type Task } from '@backend/domain';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import type { BranchMember } from '@core/workspace/branch-groups';
import { BranchGroupsStore } from '@core/workspace/branch-groups-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { taskStatusLabel } from '@features/tasks/task-status-label';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ProjectAvatar } from '@shared/project-avatar/project-avatar';
import { StatusDot } from '@shared/status-dot/status-dot';

/**
 * The branches in the compact sidebar: under a mark in the color of each
 * branch, the avatar of every project that has a workspace on it.
 */
@Component({
  selector: 'app-compact-branches',
  imports: [TranslatePipe, ProjectAvatar, StatusDot],
  templateUrl: './compact-branches.html',
  styleUrl: '../compact-column.css',
})
export class CompactBranches {
  protected readonly groups = inject(BranchGroupsStore);
  protected readonly selection = inject(SelectionStore);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly actions = inject(WorkspaceActions);
  protected readonly idle = TaskStatus.TaskStatusIdle;

  protected statusLabel(task: Task): string {
    return taskStatusLabel(task.status);
  }

  protected openMenu(event: MouseEvent, member: BranchMember): void {
    this.contextMenu.openAt(event, this.actions.menuFor(member.project, member.task));
  }
}
