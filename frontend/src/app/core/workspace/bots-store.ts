import { Injectable, computed, inject, signal } from '@angular/core';
import { TaskStatus } from '@backend/domain';
import {
  Service as BotsService,
  type Bot,
  type Conversation,
  type Draft,
} from '@backend/features/bots';
import { inDesktopHost } from '@core/runtime/desktop-host';
import type { BotMood } from '@shared/bot-avatar-parts';
import { mostUrgentStatus } from './attention';
import { ProjectsStore } from './projects-store';
import { TasksStore } from './tasks-store';

/** The mood of a bot whose agent has a status. */
export function moodOfStatus(status: TaskStatus): BotMood {
  switch (status) {
    case TaskStatus.TaskStatusRunning:
    case TaskStatus.TaskStatusCreating:
      return 'working';
    case TaskStatus.TaskStatusWaitingForInput:
      return 'waiting';
    case TaskStatus.TaskStatusFailed:
      return 'error';
    case TaskStatus.TaskStatusCompleted:
      return 'idle';
    default:
      return 'sleeping';
  }
}

/** The bots of the user, with the conversations they have. */
@Injectable({ providedIn: 'root' })
export class BotsStore {
  private readonly tasks = inject(TasksStore);
  private readonly projects = inject(ProjectsStore);

  private readonly knownConversations = new Map<string, Conversation[]>();

  readonly bots = signal<Bot[]>([]);
  /** The images of the bots that have one, as data URLs, read when first shown. */
  private readonly images = signal<Record<string, string>>({});
  private readonly requestedImages = new Set<string>();
  readonly loaded = signal(false);
  /** Whether the experiment of the bots is on, in the settings. */
  readonly enabled = signal(false);
  /** The hidden projects of the folders of the bots, left out of the projects. */
  readonly projectIds = computed(() => new Set(this.bots().map((bot) => bot.projectId)));
  /** What the bots call the user for since they looked, the most urgent first. */
  readonly call = computed(() =>
    mostUrgentStatus(
      this.tasks.needingAttention().filter((task) => this.botOfTask(task.id) !== undefined),
    ),
  );

  constructor() {
    void this.refresh();
  }

  async refresh(): Promise<void> {
    if (!inDesktopHost()) {
      return;
    }
    const [bots, enabled] = await Promise.all([BotsService.List(), BotsService.Enabled()]);
    this.bots.set(bots ?? []);
    this.enabled.set(enabled);
    this.loaded.set(true);
  }

  async setEnabled(enabled: boolean): Promise<void> {
    await BotsService.SetEnabled(enabled);
    this.enabled.set(enabled);
  }

  /** The bot whose workspace a task is, if any. */
  botOfTask(taskId: string): Bot | undefined {
    return this.bots().find((bot) => bot.taskId === taskId);
  }

  find(botId: string): Bot | undefined {
    return this.bots().find((bot) => bot.id === botId);
  }

  /** The most urgent status of the conversations of a bot. */
  statusOf(bot: Bot): TaskStatus {
    const task = this.tasks.tasks().find((candidate) => candidate.id === bot.taskId);
    return task?.status ?? TaskStatus.TaskStatusIdle;
  }

  /** Clears the finished conversations of a bot the user looked at. */
  markSeen(taskId: string): void {
    if (inDesktopHost()) {
      this.tasks.markSeen(taskId);
    }
  }

  /** What the bot does, as its face shows it, from the agents of its conversations. */
  moodOf(bot: Bot): BotMood {
    return moodOfStatus(this.statusOf(bot));
  }

  async create(draft: Draft): Promise<Bot> {
    const bot = await BotsService.Create(draft);
    await Promise.all([this.refresh(), this.tasks.refresh(), this.projects.refresh()]);
    return bot;
  }

  async update(botId: string, draft: Draft): Promise<Bot> {
    const bot = await BotsService.Update(botId, draft);
    await Promise.all([this.refresh(), this.tasks.refresh(), this.projects.refresh()]);
    return bot;
  }

  /** The image of a bot, once read; empty before, or without one. */
  imageOf(botId: string): string {
    return this.images()[botId] ?? '';
  }

  async loadImage(botId: string, force = false): Promise<void> {
    if (this.requestedImages.has(botId) && !force) {
      return;
    }
    this.requestedImages.add(botId);
    const image = await BotsService.Image(botId);
    this.images.update((images) => ({ ...images, [botId]: image }));
  }

  /** Gives a bot the image of a file, which shows in place of its drawn face. */
  async setImage(botId: string, path: string): Promise<void> {
    await BotsService.SetImage(botId, path);
    await Promise.all([this.refresh(), this.loadImage(botId, true)]);
  }

  async removeImage(botId: string): Promise<void> {
    await BotsService.RemoveImage(botId);
    this.images.update(({ [botId]: _removed, ...others }) => others);
    this.requestedImages.delete(botId);
    await this.refresh();
  }

  soul(botId: string): Promise<string> {
    return BotsService.Soul(botId);
  }

  /** The soul.md as written, with the marks of its temperament, for an editor. */
  soulSource(botId: string): Promise<string> {
    return BotsService.SoulSource(botId);
  }

  setSoul(botId: string, text: string): Promise<void> {
    return BotsService.SetSoul(botId, text);
  }

  /** The path of the soul.md of a bot, to open in an editor. */
  soulFile(botId: string): Promise<string> {
    return BotsService.SoulFile(botId);
  }

  async remove(botId: string): Promise<void> {
    await BotsService.Delete(botId);
    await Promise.all([this.refresh(), this.tasks.refresh(), this.projects.refresh()]);
  }

  async conversations(botId: string): Promise<Conversation[]> {
    const conversations = (await BotsService.Conversations(botId)) ?? [];
    this.knownConversations.set(botId, conversations);
    return conversations;
  }

  /** The conversations of a bot as last read, to show at once while they are read again. */
  knownConversationsOf(botId: string): Conversation[] | undefined {
    return this.knownConversations.get(botId);
  }

  renameConversation(botId: string, terminalId: string, title: string): Promise<void> {
    return BotsService.RenameConversation(botId, terminalId, title);
  }

  deleteConversation(botId: string, terminalId: string): Promise<number> {
    return BotsService.DeleteConversation(botId, terminalId);
  }

  startConversation(botId: string, prompt: string): Promise<string> {
    return BotsService.StartConversation(botId, prompt);
  }

  resumeConversation(botId: string, sessionId: string, prompt: string): Promise<string> {
    return BotsService.ResumeConversation(botId, sessionId, prompt);
  }
}
