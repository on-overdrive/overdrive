import { Component, computed, inject, signal } from '@angular/core';
import { TaskStatus, TerminalRole } from '@backend/domain';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentStatusesStore } from '@core/workspace/agent-statuses-store';
import { RemoteControlStore } from '@core/workspace/remote-control-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { ChatPreferenceStore } from '@features/chat/chat-preference-store';
import { panesOf } from '@features/layout/layout-operations';
import { LayoutsStore } from '@features/layout/layouts-store';
import { TerminalStatesStore } from '@features/layout/terminal-states-store';
import { Icon } from '@shared/icon';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { openExternalUrl } from '@core/runtime/external-link';

/** The agent with a remote control. */
const REMOTE_CONTROL_PROVIDER = 'claude-code';
/** How long the remote control may take to start before it can be asked again. */
const SWITCH_ON_TIMEOUT_MILLISECONDS = 10_000;

/**
 * The phone of the status bar, while the focused pane runs Claude Code: lit
 * once its remote control is on. A click switches it on, then opens its page.
 */
@Component({
  selector: 'app-remote-control-button',
  imports: [Icon, TranslatePipe],
  template: `
    @if (agent()) {
      <button
        type="button"
        [class.active]="page()"
        [disabled]="starting()"
        [attr.aria-label]="label() | t"
        [title]="label() | t"
        (click)="press()"
      >
        <app-icon name="remoteControl" [size]="14" />
      </button>
    }
  `,
  styles: `
    :host {
      display: inline-flex;
    }
    /* Without Claude Code on screen, it leaves no gap in the bar. */
    :host:empty {
      display: none;
    }
    button {
      display: inline-flex;
      align-items: center;
      height: var(--status-item-height, 22px);
      padding: 0 var(--space-3);
      border: none;
      border-radius: var(--radius-sm);
      background: none;
      color: var(--color-text-muted);
      cursor: pointer;
    }
    button:hover {
      background: var(--color-hover);
      color: var(--color-text-strong);
    }
    button.active {
      background: var(--color-accent-soft);
      color: var(--color-accent-strong);
    }
  `,
})
export class RemoteControlButton {
  private readonly tasks = inject(TasksStore);
  private readonly layouts = inject(LayoutsStore);
  private readonly terminalStates = inject(TerminalStatesStore);
  private readonly agentStatuses = inject(AgentStatusesStore);
  private readonly remoteControl = inject(RemoteControlStore);
  private readonly chat = inject(ChatPreferenceStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);
  /**
   * The terminal whose remote control is starting. Asked twice, Claude Code
   * would offer to disconnect instead.
   */
  private readonly startingTerminal = signal('');

  /** The running Claude Code of the focused pane. */
  protected readonly agent = computed(() => {
    const task = this.tasks.selectedTask();
    const root = task && this.layouts.activeRoot(task.id);
    if (!root) {
      return undefined;
    }
    const focused = this.layouts.focusedPane()[task.id];
    const pane = panesOf(root).find((candidate) => candidate.paneId === focused);
    if (!pane?.paneId || pane.role !== TerminalRole.TerminalRoleAgent) {
      return undefined;
    }
    const provider = pane.providerIdentifier || task.providerIdentifier;
    return provider === REMOTE_CONTROL_PROVIDER && this.terminalStates.stateOf(pane.paneId).running
      ? { taskId: task.id, terminalId: pane.paneId }
      : undefined;
  });
  protected readonly page = computed(() => {
    const agent = this.agent();
    return agent ? this.remoteControl.pageOf(agent.terminalId) : '';
  });
  protected readonly starting = computed(
    () => !this.page() && this.agent()?.terminalId === this.startingTerminal(),
  );
  protected readonly label = computed(() =>
    this.page()
      ? 'Remote control is on: open the session on claude.ai'
      : 'Turn on remote control, to continue from your phone or the web',
  );

  protected async press(): Promise<void> {
    const agent = this.agent();
    if (!agent) {
      return;
    }
    if (this.page()) {
      void openExternalUrl(this.page());
      return;
    }
    // The Enter that sends the command would answer the question instead.
    if (this.agentStatuses.statusOf(agent.terminalId) === TaskStatus.TaskStatusWaitingForInput) {
      this.toasts.show(this.i18n.t('Answer the agent before turning on remote control'));
      return;
    }
    this.startingTerminal.set(agent.terminalId);
    try {
      await this.remoteControl.switchOn(agent.taskId, agent.terminalId);
      setTimeout(() => {
        this.finishStarting(agent.terminalId);
        this.offerTerminal(agent.terminalId);
      }, SWITCH_ON_TIMEOUT_MILLISECONDS);
    } catch (error) {
      this.finishStarting(agent.terminalId);
      this.toasts.showFailure(error);
    }
  }

  /**
   * Claude Code may ask to confirm, in its terminal only. While the chat
   * covers it, says so rather than leave the chat unasked.
   */
  private offerTerminal(terminalId: string): void {
    if (this.remoteControl.pageOf(terminalId) || !this.chat.showsChat(terminalId)) {
      return;
    }
    this.toasts.show(
      this.i18n.t(
        'Remote control is not on yet: the agent may be asking something in its terminal',
      ),
      'information',
      { label: 'Show', run: () => this.chat.setShowsTerminal(terminalId, true) },
    );
  }

  private finishStarting(terminalId: string): void {
    this.startingTerminal.update((current) => (current === terminalId ? '' : current));
  }
}
