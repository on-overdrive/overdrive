import { Component, computed, effect, inject, untracked, viewChild } from '@angular/core';
import { TaskStatus } from '@backend/domain';
import { Service as ConversationsService } from '@backend/features/conversations';
import { ToastStore, type ToastAction } from '@core/notifications/toast-store';
import { AgentStatusesStore } from '@core/workspace/agent-statuses-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { ChatComposer } from '@features/chat/chat-composer/chat-composer';
import type { Suggestion } from '@features/chat/chat-suggestions/chat-suggestions';
import { FactoryStore } from '@features/factory/factory-store';
import type { FactoryTask } from '@features/factory/factory-task';
import { FactoryViewStore } from '@features/factory/factory-view-store';
import { InstructionsStore } from '@features/factory/instructions-store';
import { WorkflowAssistantStore } from '@features/factory/workflow-assistant-store';
import {
  matchingMentions,
  mentionedTasks,
  mentionsOf,
  withoutMentions,
} from '@features/factory/task-mentions';
import { agentTerminalId, TerminalStatesStore } from '@features/layout/terminal-states-store';
import { ContextUsage } from '@features/task-view/context-usage/context-usage';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { FactoryAssistantChips } from '../factory-assistant-chips/factory-assistant-chips';
import { FactoryAnswer } from '../factory-answer/factory-answer';

const MENTION_LIMIT = 8;
/** Writes about the workflow, even while a task is chosen. */
const FACTORY_MENTION = 'factory';
const FACTORY_MENTIONED = /(^|\s)@factory(?=$|[\s.,;:!?])[.,;:!?]*/giu;

/**
 * The message field of the chats, over the factory: it writes to the agents
 * mentioned, or else to that of the chosen task, and has the tools of the
 * agent when there is only one. Without any, or with @factory, it asks the
 * default agent to change the workflow on screen.
 */
@Component({
  selector: 'app-factory-composer',
  host: { '[class.docked]': 'views.chatShown() || views.figuresShown()' },
  imports: [ChatComposer, ContextUsage, FactoryAnswer, FactoryAssistantChips, TranslatePipe],
  templateUrl: './factory-composer.html',
  styleUrl: './factory-composer.css',
})
export class FactoryComposer {
  private readonly factory = inject(FactoryStore);
  protected readonly views = inject(FactoryViewStore);
  private readonly instructions = inject(InstructionsStore);
  private readonly terminals = inject(TerminalStatesStore);
  private readonly statuses = inject(AgentStatusesStore);
  private readonly agents = inject(AgentsStore);
  private readonly selection = inject(SelectionStore);
  private readonly panels = inject(PanelsStore);
  protected readonly assistant = inject(WorkflowAssistantStore);
  private readonly i18n = inject(I18nStore);
  private readonly toasts = inject(ToastStore);
  private readonly composer = viewChild.required(ChatComposer);

  private readonly mentions = computed(() => mentionsOf(this.factory.tasks()));
  /** A task with the same name keeps its mention. */
  private readonly factoryMentioned = computed(
    () =>
      !this.mentions().has(FACTORY_MENTION) &&
      this.composer().text().search(FACTORY_MENTIONED) >= 0,
  );
  private readonly recipients = computed(() => {
    if (this.factoryMentioned()) {
      return [];
    }
    const mentioned = mentionedTasks(this.composer().text(), this.mentions());
    const selected = this.factory.selected();
    return mentioned.length > 0 ? mentioned : selected ? [selected] : [];
  });
  /** Whether the message is about the workflow, rather than for the agent of a task. */
  protected readonly asksFactory = computed(() => this.recipients().length === 0);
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
  protected readonly running = computed(() =>
    this.asksFactory()
      ? this.assistant.pending()
      : this.terminals.stateOf(this.terminalId()).running,
  );
  protected readonly working = computed(
    () =>
      this.running() &&
      (this.asksFactory() ||
        this.statuses.statusOf(this.terminalId()) === TaskStatus.TaskStatusRunning),
  );
  protected readonly held = computed(() =>
    this.asksFactory() ? this.assistant.pending() : this.instructions.sending(),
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
  protected readonly suggested = (query: string): Suggestion[] => [
    ...this.suggestedFactory(query),
    ...matchingMentions(this.mentions(), query, MENTION_LIMIT).map(([name, entry]) => ({
      key: `task:${entry.task.id}`,
      icon: entry.look.icon,
      label: entry.task.title,
      detail: entry.stage.name,
      hint: entry.look.label,
      insert: `@${name}`,
      continues: false,
    })),
  ];

  private suggestedFactory(query: string): Suggestion[] {
    if (this.mentions().has(FACTORY_MENTION) || !FACTORY_MENTION.startsWith(query.toLowerCase())) {
      return [];
    }
    return [
      {
        key: FACTORY_MENTION,
        icon: 'factory',
        label: this.i18n.t('This workflow'),
        detail: this.factory.workflow()?.name ?? '',
        hint: '',
        insert: `@${FACTORY_MENTION}`,
        continues: false,
      },
    ];
  }

  /** Asks for a change of the workflow, and gives the message back when nothing came of it. */
  private async askFactory(written: string): Promise<void> {
    const question = withoutMentions(written, this.mentions())
      .replace(FACTORY_MENTIONED, '$1')
      .trim();
    if (!question || !(await this.assistant.ask(question))) {
      await Promise.resolve();
      // What the user wrote meanwhile stays.
      if (!this.composer().text().trim()) {
        this.composer().restore(written);
      }
    }
  }

  /** Sends a message to its agents, and gives it back for those that did not get it. */
  protected async send(written: string): Promise<void> {
    if (this.asksFactory()) {
      return this.askFactory(written);
    }
    const mentions = this.mentions();
    const recipients = this.recipients();
    const tasks = recipients.map((entry) => entry.task);
    const message = withoutMentions(written, mentions);
    const missed = message
      ? await this.instructions.send(tasks, message, this.toConversation(recipients))
      : tasks;
    if (missed.length === 0) {
      if (this.views.chatShown() && recipients.length === 1) {
        this.factory.showTask(recipients[0]);
      }
      return;
    }
    // The field empties itself once the message is handed over.
    await Promise.resolve();
    const names = [...mentions].filter(([, entry]) => missed.includes(entry.task));
    this.composer().restore(names.map(([name]) => `@${name} `).join('') + message);
  }

  /** Leads to the answer of the agent, when a single one was written to from the graph. */
  private toConversation(recipients: readonly FactoryTask[]): ToastAction | undefined {
    const [entry, second] = recipients;
    if (second || this.views.chatShown()) {
      return undefined;
    }
    return {
      label: 'See the conversation',
      run: () => {
        this.factory.showTask(entry);
        this.views.view.set('chat');
      },
    };
  }

  protected async stop(): Promise<void> {
    if (this.asksFactory()) {
      this.assistant.stop();
      return;
    }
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
