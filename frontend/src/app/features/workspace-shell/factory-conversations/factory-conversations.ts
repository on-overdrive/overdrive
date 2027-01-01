import { Component, computed, effect, inject, untracked } from '@angular/core';
import { ToastStore } from '@core/notifications/toast-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { ChatPreferenceStore } from '@features/chat/chat-preference-store';
import { ChatView } from '@features/chat/chat-view/chat-view';
import { FactoryStore } from '@features/factory/factory-store';
import { FactoryViewStore } from '@features/factory/factory-view-store';
import { InstructionsStore } from '@features/factory/instructions-store';
import { WorkflowAssistantStore } from '@features/factory/workflow-assistant-store';
import { agentTerminalId, TerminalStatesStore } from '@features/layout/terminal-states-store';
import { ContextUsage } from '@features/task-view/context-usage/context-usage';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { IconButton } from '@shared/icon-button/icon-button';
import { SelectMenu } from '@shared/select-menu/select-menu';
import { FactoryComposer } from '../factory-composer/factory-composer';
import { WorkflowConversation } from '../workflow-conversation/workflow-conversation';

/**
 * Where the user writes in the factory: a message field over the graph, or in
 * place of the graph the conversation with the agent of the chosen task, that
 * about the workflow without one.
 */
@Component({
  selector: 'app-factory-conversations',
  host: { '[class.chat]': 'views.chatShown()' },
  imports: [
    ChatView,
    ContextUsage,
    FactoryComposer,
    IconButton,
    SelectMenu,
    TranslatePipe,
    WorkflowConversation,
  ],
  templateUrl: './factory-conversations.html',
  styleUrl: './factory-conversations.css',
})
export class FactoryConversations {
  protected readonly views = inject(FactoryViewStore);
  protected readonly assistant = inject(WorkflowAssistantStore);
  private readonly factory = inject(FactoryStore);
  private readonly instructions = inject(InstructionsStore);
  private readonly terminals = inject(TerminalStatesStore);
  private readonly chatPreferences = inject(ChatPreferenceStore);
  private readonly selection = inject(SelectionStore);
  private readonly panels = inject(PanelsStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);

  protected readonly task = computed(() => this.factory.selected()?.task);
  private readonly taskId = computed(() => this.task()?.id ?? '');
  protected readonly terminalId = computed(() => agentTerminalId(this.taskId()));
  protected readonly running = computed(() => this.terminals.stateOf(this.terminalId()).running);
  /** The conversations to choose from: that about the workflow has no task. */
  protected readonly conversations = computed(() => [
    { value: '', label: this.i18n.t('This workflow') },
    ...this.factory.inWorkflow().map(({ task }) => ({ value: task.id, label: task.title })),
  ]);

  constructor() {
    effect(() => {
      const taskId = this.taskId();
      if (this.views.chatShown() && taskId) {
        untracked(() => {
          this.terminals
            .refresh(agentTerminalId(taskId))
            .catch((error: unknown) => this.toasts.showFailure(error));
        });
      }
    });
  }

  protected choose(taskId: string): void {
    const entry = this.factory.entryOf(taskId);
    if (entry) {
      this.factory.showTask(entry);
    } else {
      this.factory.showStage(this.factory.stage()?.id ?? '');
    }
  }

  /** Starts a stopped agent again with a message. */
  protected readonly resume = async (message: string): Promise<void> => {
    if (!(await this.instructions.tell(this.taskId(), message))) {
      // Gives the message back to the field.
      throw new Error(this.i18n.t('The agent was not resumed: your message is still here'));
    }
  };

  /** Shows the task, where the agent asks something only its terminal shows. */
  protected openTerminal(): void {
    this.chatPreferences.setShowsTerminal(this.terminalId(), true);
    this.selection.select(this.taskId());
    this.panels.closeFactory();
  }
}
