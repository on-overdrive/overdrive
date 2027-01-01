import { Injectable, signal } from '@angular/core';
import type { AgentSession } from '@backend/domain';

/** What the sidebar lists: the projects, the branches, or the bots. */
export type SidebarView = 'projects' | 'branches' | 'bots';

const VIEW_STORAGE_KEY = 'overdrive.sidebar-view';
const LAST_BOT_STORAGE_KEY = 'overdrive.last-bot';

/** In place of a project, lets an agent choose the one a new task is for. */
export const AUTOMATIC_PROJECT = 'automatic';

/** The agent offered for a new task, and how it runs; empty for the defaults. */
export interface NewTaskAgent {
  providerIdentifier: string;
  model: string;
  effort: string;
  mode: string;
}

/** Where a new task starts in the factory. */
export interface FactoryPlace {
  workflowId: string;
  stageId: string;
}

/**
 * The task on screen, or the bot in its place, and the view of the sidebar,
 * kept in step: the bots view shows the last bot, the others the last task.
 */
@Injectable({ providedIn: 'root' })
export class SelectionStore {
  readonly taskId = signal('');
  /** Bumped each time a task or a bot is chosen, even the one already on screen. */
  readonly choices = signal(0);
  /** The bot on screen, in place of a task; empty when none is. */
  readonly botId = signal('');
  /** The view of the sidebar, kept on this computer. */
  readonly sidebarView = signal<SidebarView>(readView());
  /** The bot the bots view shows again, kept while another view is on screen. */
  private lastBotId = readStored(LAST_BOT_STORAGE_KEY) ?? '';
  /** Whether the screen of a bot shows, with the bot it changes, empty for a new one. */
  readonly botIdForEditing = signal<string | undefined>(undefined);
  /** Whether the Skills & tools screen shows, in place of the bot. */
  readonly skillsOpen = signal(false);
  /** The project a new task is created in, or AUTOMATIC_PROJECT. */
  readonly projectIdForNewTask = signal<string | undefined>(undefined);
  /** The agent the new task is offered; undefined for the usual one. */
  readonly agentForNewTask = signal<NewTaskAgent | undefined>(undefined);
  /** Where the new task starts in the factory; undefined for a task that is not in it. */
  readonly factoryPlaceForNewTask = signal<FactoryPlace | undefined>(undefined);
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

  constructor() {
    // Opened on the bots view, the window shows the bot it showed last.
    if (this.sidebarView() === 'bots') {
      this.botId.set(this.lastBotId);
    }
  }

  /** Shows a task; from the bots view, the sidebar goes back to the projects. */
  select(taskId: string): void {
    this.choices.update((count) => count + 1);
    this.selectBehind(taskId);
  }

  /** Selects a task without bringing it forward from behind the factory. */
  selectBehind(taskId: string): void {
    this.botId.set('');
    this.leaveBotScreens();
    this.taskId.set(taskId);
    if (this.sidebarView() === 'bots') {
      this.setSidebarView('projects');
    }
  }

  /** Shows a bot in place of the task, with the bots in the sidebar; empty shows none. */
  selectBot(botId: string): void {
    this.choices.update((count) => count + 1);
    this.botId.set(botId);
    this.leaveBotScreens();
    if (botId) {
      this.rememberBot(botId);
      this.setSidebarView('bots');
    }
  }

  /**
   * Switches the sidebar: the bots view resumes the last bot, the others put
   * the last task back on screen.
   */
  changeSidebarView(view: SidebarView): void {
    if (view !== 'bots') {
      this.leaveBotScreens();
    }
    if (view === 'bots') {
      this.botId.set(this.lastBotId);
    } else if (this.botId()) {
      this.rememberBot(this.botId());
      this.botId.set('');
    }
    this.setSidebarView(view);
  }

  /** Shows the Skills & tools screen, over the screen of a bot. */
  openSkills(): void {
    this.botIdForEditing.set(undefined);
    this.skillsOpen.set(true);
    this.setSidebarView('bots');
  }

  openNewTask(projectId: string, agent?: NewTaskAgent, factoryPlace?: FactoryPlace): void {
    this.agentForNewTask.set(agent);
    this.factoryPlaceForNewTask.set(factoryPlace);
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

  private leaveBotScreens(): void {
    this.skillsOpen.set(false);
    this.botIdForEditing.set(undefined);
  }

  private rememberBot(botId: string): void {
    this.lastBotId = botId;
    writeStored(LAST_BOT_STORAGE_KEY, botId);
  }

  private setSidebarView(view: SidebarView): void {
    this.sidebarView.set(view);
    writeStored(VIEW_STORAGE_KEY, view);
  }
}

function readView(): SidebarView {
  const saved = readStored(VIEW_STORAGE_KEY);
  return saved === 'branches' || saved === 'bots' ? saved : 'projects';
}

function readStored(key: string): string | null {
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}

function writeStored(key: string, value: string): void {
  try {
    localStorage.setItem(key, value);
  } catch {
    // The choice applies to this session only.
  }
}
