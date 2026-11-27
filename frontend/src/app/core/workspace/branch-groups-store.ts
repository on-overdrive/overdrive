import { Injectable, computed, inject } from '@angular/core';
import type { Task } from '@backend/domain';
import { defaultAvatarColor } from '@shared/avatar-colors';
import { ProjectsStore } from './projects-store';
import { TasksStore } from './tasks-store';
import { groupByBranch, type BranchGroup } from './branch-groups';

/**
 * The changes made of one branch in several projects, such as a library and
 * the API that uses it, so the interface can show them together.
 */
@Injectable({ providedIn: 'root' })
export class BranchGroupsStore {
  private readonly tasks = inject(TasksStore);
  private readonly projects = inject(ProjectsStore);

  readonly groups = computed(() => groupByBranch(this.tasks.tasks(), this.projects.visible()));
  private readonly groupsByBranch = computed(
    () => new Map(this.groups().map((group) => [group.branch, group])),
  );

  /** The group of a workspace when its branch is checked out in other projects too. */
  linkedGroupOf(task: Task): BranchGroup | undefined {
    const group = this.groupsByBranch().get(task.branch);
    return group &&
      group.projectCount > 1 &&
      group.members.some((member) => member.task.id === task.id)
      ? group
      : undefined;
  }

  /** The color of a branch, the same everywhere and on every launch. */
  colorOf(branch: string): string {
    return defaultAvatarColor(branch);
  }
}
