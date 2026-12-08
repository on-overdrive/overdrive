import { Injectable, computed, inject, signal } from '@angular/core';
import { Service as UsageService, type PromptCache } from '@backend/features/usage';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { cachesByTask, warmAgentCaches, type AgentCache, type TaskCache } from './prompt-caches';
import { TasksStore } from './tasks-store';

/** Pause between two readings of the transcripts, which agents write as they go. */
const READ_INTERVAL_MILLISECONDS = 60_000;
/** Pause between two updates of the time left, shown in minutes. */
const TICK_MILLISECONDS = 10_000;
/** Wait after an agent event, so a burst of them reads the transcripts once. */
const EVENT_DELAY_MILLISECONDS = 2_000;

/**
 * Which Claude Code agents still have a warm prompt cache, one per session
 * Overdrive ran, read from their transcripts: resuming one before it goes
 * cold costs less.
 */
@Injectable({ providedIn: 'root' })
export class PromptCacheStore {
  private readonly tasks = inject(TasksStore);
  private readonly caches = signal<PromptCache[]>([]);
  readonly now = signal(Date.now());
  private pendingRead: ReturnType<typeof setTimeout> | undefined;

  readonly agents = computed(() => warmAgentCaches(this.tasks.tasks(), this.caches(), this.now()));
  readonly byTask = computed(() => cachesByTask(this.agents()));
  private readonly byTerminal = computed(
    () => new Map(this.agents().map((agent) => [agent.terminalId, agent])),
  );

  constructor() {
    if (!inDesktopHost()) {
      return;
    }
    void this.read();
    setInterval(() => void this.read(), READ_INTERVAL_MILLISECONDS);
    setInterval(() => this.now.set(Date.now()), TICK_MILLISECONDS);
    // An answer starts a cache again; a session gets its identifier or ends.
    for (const event of [
      'usage:changed',
      'agent:status-changed',
      'session:changed',
      'task:removed',
    ]) {
      onRuntimeEvent(event, () => this.readSoon());
    }
  }

  /** The warm caches of the agents of a task, its worktree or project folder. */
  ofTask(taskId: string): TaskCache | undefined {
    return this.byTask().get(taskId);
  }

  /** The cache of the agent session running, or last run, in a terminal. */
  ofTerminal(terminalId: string): AgentCache | undefined {
    return this.byTerminal().get(terminalId);
  }

  private readSoon(): void {
    clearTimeout(this.pendingRead);
    this.pendingRead = setTimeout(() => void this.read(), EVENT_DELAY_MILLISECONDS);
  }

  private async read(): Promise<void> {
    try {
      this.caches.set((await UsageService.PromptCaches()) ?? []);
      this.now.set(Date.now());
    } catch {
      // Unreadable transcripts only hide the indicators until the next reading.
    }
  }
}
