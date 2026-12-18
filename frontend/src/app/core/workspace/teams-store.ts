import { Injectable, computed, inject } from '@angular/core';
import { TaskKind, type Task } from '@backend/domain';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { BotsStore } from './bots-store';
import { ProjectsStore } from './projects-store';
import { SelectionStore } from './selection-store';
import { TasksStore } from './tasks-store';

/** The suffix of the terminal of the first agent of a task, as the backend names it. */
const FIRST_AGENT_SUFFIX = ':agent';

/**
 * Who leads whom: an agent leads the tasks it started, which answer to it
 * until it is deleted. A bot leads from its own workspace, named after it.
 */
@Injectable({ providedIn: 'root' })
export class TeamsStore {
  private readonly tasks = inject(TasksStore);
  private readonly projects = inject(ProjectsStore);
  private readonly selection = inject(SelectionStore);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly bots = inject(BotsStore);

  private readonly byId = computed(
    () => new Map(this.tasks.tasks().map((task) => [task.id, task])),
  );
  private readonly ledBy = computed(() => {
    const ledBy = new Map<string, Task[]>();
    for (const task of this.tasks.tasks()) {
      if (task.leadTaskId && this.byId().has(task.leadTaskId)) {
        ledBy.set(task.leadTaskId, [...(ledBy.get(task.leadTaskId) ?? []), task]);
      }
    }
    return ledBy;
  });

  /**
   * The tasks a workspace leads or, with a terminal, those its agent in that
   * terminal leads.
   */
  membersOf(task: Task, terminalId = ''): Task[] {
    const members = this.ledBy().get(task.id) ?? [];
    if (!terminalId) {
      return members;
    }
    const firstAgent = task.id + FIRST_AGENT_SUFFIX;
    return members.filter((member) => (member.leadTerminalId || firstAgent) === terminalId);
  }

  /** The task that leads this one, while it exists. */
  leadOf(task: Task): Task | undefined {
    return task.leadTaskId ? this.byId().get(task.leadTaskId) : undefined;
  }

  /** Whether a terminal runs the first agent of its task, the one a lead hears from. */
  isFirstAgent(task: Task, terminalId: string): boolean {
    return terminalId === task.id + FIRST_AGENT_SUFFIX;
  }

  /** Shows a task of the team, without choosing the row the click was in. */
  goTo(event: Event, task: Task): void {
    event.stopPropagation();
    const bot = this.bots.botOfTask(task.id);
    if (bot && this.bots.enabled()) {
      this.selection.selectBot(bot.id);
    } else {
      this.selection.select(task.id);
    }
  }

  /** Shows the only member, or a menu of the members to choose from. */
  openMembers(event: MouseEvent, members: Task[]): void {
    if (members.length === 1) {
      this.goTo(event, members[0]);
      return;
    }
    this.contextMenu.openBelow(
      event,
      members.map((member) => ({
        label: this.nameOf(member),
        icon: 'branch' as const,
        run: () => this.selection.select(member.id),
      })),
    );
  }

  /** A workspace named by its project and its title, such as "overdrive / main". */
  nameOf(task: Task): string {
    const bot = this.bots.botOfTask(task.id);
    if (bot) {
      return bot.name;
    }
    const project = this.projects.find(task.projectId);
    return project ? `${project.name} / ${this.titleOf(task)}` : this.titleOf(task);
  }

  /** A workspace named as seen from another: without the project they share. */
  nameFrom(task: Task, seenFrom: Task): string {
    return task.projectId === seenFrom.projectId && !this.bots.botOfTask(task.id)
      ? this.titleOf(task)
      : this.nameOf(task);
  }

  private titleOf(task: Task): string {
    return task.kind === TaskKind.TaskKindMain
      ? task.branch || this.projects.find(task.projectId)?.baseBranch || ''
      : task.title;
  }
}
