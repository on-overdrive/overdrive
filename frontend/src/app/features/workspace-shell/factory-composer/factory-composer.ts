import { Component, computed, effect, inject, untracked, viewChild } from '@angular/core';
import { TaskStatus } from '@backend/domain';
import { Service as ConversationsService } from '@backend/features/conversations';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentStatusesStore } from '@core/workspace/agent-statuses-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { ChatComposer } from '@features/chat/chat-composer/chat-composer';
import type { Suggestion } from '@features/chat/chat-suggestions/chat-suggestions';
import { FactoryStore } from '@features/factory/factory-store';
import { InstructionsStore } from '@features/factory/instructions-store';
import {
  matchingMentions,
  mentionedTasks,
  mentionsOf,
  withoutMentions,
} from '@features/factory/task-mentions';
import { agentTerminalId, TerminalStatesStore } from '@features/layout/terminal-states-store';
import { ContextUsage } from '@features/task-view/context-usage/context-usage';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

const MENTION_LIMIT = 8;

/**
 * The message field of the chats, over the factory: it writes to the agents
 * mentioned, or else to that of the chosen task, and has the tools of the
 * agent when there is only one.
 */
@Component({
  selector: 'app-factory-composer',
  imports: [ChatComposer, ContextUsage, TranslatePipe],
  templateUrl: './factory-composer.html',
  styleUrl: './factory-composer.css',
})
export class FactoryComposer {
  private readonly factory = inject(FactoryStore);
  private readonly instructions = inject(InstructionsStore);
  private readonly terminals = inject(TerminalStatesStore);
  private readonly statuses = inject(AgentStatusesStore);
  private readonly agents = inject(AgentsStore);
  private readonly selection = inject(SelectionStore);
  private readonly panels = inject(PanelsStore);
  private readonly toasts = inject(ToastStore);
  private readonly composer = viewChild.required(ChatComposer);

  private readonly mentions = computed(() => mentionsOf(this.factory.tasks()));
  private readonly recipients = computed(() => {
    const mentioned = mentionedTasks(this.composer().text(), this.mentions());
    const selected = this.factory.selected();
    return mentioned.length > 0 ? mentioned : selected ? [selected] : [];
  });
  protected readonly names = computed(() =>
    this.recipients()
      .map((entry) => entry.task.title)
      .join(', '),
  );
  /** The task written to, when there is only one. */
  protected readonly task = computed(() => {
    const [first, second] = this.recipients();
    return second ? undefined : first?.task;
  });
  private readonly taskId = computed(() => this.task()?.id ?? '');
  protected readonly terminalId = computed(() =>
    this.taskId() ? agentTerminalId(this.taskId()) : '',
  );
  protected readonly agentName = computed(() =>
    this.agents.displayName(this.task()?.providerIdentifier ?? ''),
  );
  protected readonly running = computed(() => this.terminals.stateOf(this.terminalId()).running);
  protected readonly working = computed(
    () =>
      this.running() && this.statuses.statusOf(this.terminalId()) === TaskStatus.TaskStatusRunning,
  );
  protected readonly held = computed(
    () => this.recipients().length === 0 || this.instructions.sending(),
  );

  constructor() {
    effect(() => {
      const taskId = this.taskId();
      if (taskId) {
        untracked(() => {
          const failed = (error: unknown) => this.toasts.showFailure(error);
          this.terminals.refresh(agentTerminalId(taskId)).catch(failed);
          this.statuses.load(taskId).catch(failed);
        });
      }
    });
  }

  /** The agents that match what follows an @. */
  protected readonly suggested = (query: string): Suggestion[] =>
    matchingMentions(this.mentions(), query, MENTION_LIMIT).map(([name, entry]) => ({
      key: `task:${entry.task.id}`,
      icon: entry.look.icon,
      label: entry.task.title,
      detail: entry.stage.name,
      hint: entry.look.label,
      insert: `@${name}`,
      continues: false,
    }));

  /** Sends a message to its agents, and gives it back for those that did not get it. */
  protected async send(written: string): Promise<void> {
    const mentions = this.mentions();
    const tasks = this.recipients().map((entry) => entry.task);
    const message = withoutMentions(written, mentions);
    const missed = message ? await this.instructions.send(tasks, message) : tasks;
    if (missed.length === 0) {
      return;
    }
    // The field empties itself once the message is handed over.
    await Promise.resolve();
    const names = [...mentions].filter(([, entry]) => missed.includes(entry.task));
    this.composer().restore(names.map(([name]) => `@${name} `).join('') + message);
  }

  protected async stop(): Promise<void> {
    try {
      await ConversationsService.Interrupt(this.taskId(), this.terminalId());
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  /** Shows the task whose agent opens a screen in its terminal, such as that of /resume. */
  protected openTask(): void {
    const taskId = this.taskId();
    if (taskId) {
      this.selection.select(taskId);
      this.panels.closeFactory();
    }
  }
}
