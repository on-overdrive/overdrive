import { inject, Injectable } from '@angular/core';
import { ToastStore } from '@core/notifications/toast-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { ChatPreferenceStore } from '@features/chat/chat-preference-store';
import type { AgentConversations } from '@features/factory/agent-conversations';
import { LayoutsStore } from '@features/layout/layouts-store';
import { agentTerminalId } from '@features/layout/terminal-states-store';

/** Goes from the factory to the pane of the agent of a task, whatever its task showed last. */
@Injectable({ providedIn: 'root' })
export class AgentConversationOpener implements AgentConversations {
  private readonly chatPreferences = inject(ChatPreferenceStore);
  private readonly layouts = inject(LayoutsStore);
  private readonly panels = inject(PanelsStore);
  private readonly selection = inject(SelectionStore);
  private readonly toasts = inject(ToastStore);

  open(taskId: string): void {
    this.selection.select(taskId);
    this.panels.closeFactory();
    this.layouts
      .load(taskId)
      .then(() => this.layouts.reveal(taskId, agentTerminalId(taskId)))
      .catch((error: unknown) => this.toasts.showFailure(error));
  }

  openTerminal(taskId: string): void {
    this.chatPreferences.setShowsTerminal(agentTerminalId(taskId), true);
    this.open(taskId);
  }
}
