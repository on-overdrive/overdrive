import { Injectable, signal } from '@angular/core';
import type { AgentSession } from '@backend/domain';

/** The task on screen; empty when none is selected. */
@Injectable({ providedIn: 'root' })
export class SelectionStore {
  readonly taskId = signal('');
  /** The bot on screen, in place of a task; empty when none is. */
  readonly botId = signal('');
  /** Whether the bot dialog is open, with the bot it changes, empty for a new one. */
  readonly botIdForEditing = signal<string | undefined>(undefined);
  /** The project a new task is created in. */
  readonly projectIdForNewTask = signal<string | undefined>(undefined);
  /** The workspace a new agent starts in. */
  readonly taskIdForNewAgent = signal<string | undefined>(undefined);
  /** The session whose work goes to another agent. */
  readonly sessionForTransfer = signal<AgentSession | undefined>(undefined);
  readonly cloneOpen = signal(false);
  /** The project whose icon the user customises. */
  readonly projectIdForAvatar = signal<string | undefined>(undefined);
  /** The group dialog: no group to create one, with the project to put in it. */
  readonly groupDialog = signal<{ groupId?: string; projectId?: string } | undefined>(undefined);
  /** The project the user opens an existing branch of. */
  readonly projectIdForBranch = signal<string | undefined>(undefined);
  /** The worktree whose deletion the user is confirming. */
  readonly taskIdForDeletion = signal<string | undefined>(undefined);

  select(taskId: string): void {
    this.botId.set('');
    this.taskId.set(taskId);
  }

  selectBot(botId: string): void {
    this.botId.set(botId);
  }

  openNewTask(projectId: string): void {
    this.projectIdForNewTask.set(projectId);
  }

  closeNewTask(): void {
    this.projectIdForNewTask.set(undefined);
  }

  openDeletion(taskId: string): void {
    this.taskIdForDeletion.set(taskId);
  }

  closeDeletion(): void {
    this.taskIdForDeletion.set(undefined);
  }

  openNewAgent(taskId: string): void {
    this.taskIdForNewAgent.set(taskId);
  }

  closeNewAgent(): void {
    this.taskIdForNewAgent.set(undefined);
  }
}
