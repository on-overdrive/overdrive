import { Component, inject } from '@angular/core';
import { TaskStatus, type Task } from '@backend/domain';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import type { BranchMember } from '@core/workspace/branch-groups';
import { BranchGroupsStore } from '@core/workspace/branch-groups-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { taskStatusLabel } from '@features/tasks/task-status-label';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ProjectAvatar } from '@shared/project-avatar';
import { StatusDot } from '@shared/status-dot';

/**
 * The branches in the compact sidebar: under a mark in the color of each
 * branch, the avatar of every project that has a workspace on it.
 */
@Component({
  selector: 'app-compact-branches',
  imports: [TranslatePipe, ProjectAvatar, StatusDot],
  template: `
    <nav class="column" [attr.aria-label]="'Branches' | t">
      @for (group of groups.groups(); track group.branch) {
        <div class="entry">
          <div
            class="group-divider"
            role="separator"
            [title]="group.branch"
            [attr.aria-label]="group.branch"
          >
            <span class="mark" [style.background]="groups.colorOf(group.branch)"></span>
          </div>
          @for (member of group.members; track member.task.id) {
            <button
              type="button"
              class="tile"
              [class.selected]="member.task.id === selection.taskId()"
              [title]="group.branch + ' · ' + member.project.name"
              [attr.aria-label]="group.branch + ' · ' + member.project.name"
              (click)="selection.select(member.task.id)"
              (contextmenu)="openMenu($event, member)"
            >
              <app-project-avatar
                [name]="member.project.name"
                [color]="member.project.avatarColor"
                [letter]="member.project.avatarLetter"
                [size]="24"
              />
              @if (member.task.status !== idle) {
                <span class="badge">
                  <app-status-dot
                    [status]="member.task.status"
                    [label]="statusLabel(member.task) | t"
                  />
                </span>
              }
            </button>
          }
        </div>
      }
    </nav>
  `,
  styleUrl: './compact-column.css',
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
