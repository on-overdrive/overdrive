import { Component, computed, effect, inject, input } from '@angular/core';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { ToastStore } from '@core/notifications/toast-store';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { AgentModeStore } from './agent-mode-store';

/**
 * The permission mode of the agent, such as Auto or Plan, for the agents that
 * have some. Another one restarts the agent in it, resuming its conversation.
 */
@Component({
  selector: 'app-chat-mode-chip',
  imports: [Icon, TranslatePipe],
  template: `
    @if (mode(); as mode) {
      <button
        type="button"
        class="chip"
        [class.dangerous]="mode.dangerous"
        [disabled]="store.isRestarting(terminalId())"
        [attr.title]="'Switch the mode: restarts the agent and resumes the conversation' | t"
        (click)="openMenu($event)"
      >
        <app-icon name="shield" [size]="14" />
        <span>{{ mode.label | t }}</span>
        <app-icon name="chevronDown" [size]="11" />
      </button>
    }
  `,
  styles: `
    :host {
      display: contents;
    }
    .chip {
      display: inline-flex;
      align-items: center;
      gap: var(--space-2);
      height: 28px;
      padding: 0 var(--space-3);
      border: none;
      border-radius: var(--radius-md);
      background: none;
      color: var(--color-text-muted);
      font-size: var(--text-sm);
      white-space: nowrap;
      cursor: pointer;
    }
    .chip:hover:not(:disabled) {
      background: var(--color-hover);
      color: var(--color-text-strong);
    }
    .chip.dangerous {
      color: var(--color-warning);
    }
    .chip:disabled {
      opacity: 0.6;
      cursor: default;
    }
  `,
})
export class ChatModeChip {
  readonly taskId = input.required<string>();
  readonly terminalId = input.required<string>();
  readonly provider = input('');
  readonly running = input(false);
  /** The agent is in a turn, which a restart would cut short. */
  readonly working = input(false);

  protected readonly store = inject(AgentModeStore);
  private readonly menus = inject(ContextMenuStore);
  private readonly confirmations = inject(ConfirmationStore);
  private readonly toasts = inject(ToastStore);

  private readonly modes = computed(() => this.store.modesOf(this.provider()));
  protected readonly mode = computed(() =>
    this.running()
      ? this.modes().find((mode) => mode.identifier === this.store.modeOf(this.terminalId()))
      : undefined,
  );

  constructor() {
    effect(() => this.store.watch(this.taskId()));
  }

  protected openMenu(event: MouseEvent): void {
    const current = this.mode()?.identifier;
    this.menus.openBelow(
      event,
      this.modes().map((mode) => ({
        label: mode.label,
        hint: mode.description,
        icon: mode.identifier === current ? 'check' : undefined,
        tone: mode.dangerous ? 'danger' : 'neutral',
        run: () => void this.switchTo(mode.identifier),
      })),
    );
  }

  private async switchTo(mode: string): Promise<void> {
    // The chat may show another agent once the user answered.
    const [taskId, terminalId, provider] = [this.taskId(), this.terminalId(), this.provider()];
    if (mode === this.store.modeOf(terminalId)) {
      return;
    }
    if (
      this.working() &&
      !(await this.confirmations.ask({
        title: 'Switch the mode now?',
        message:
          'The agent is working: switching the mode restarts it and stops its turn. The conversation is kept.',
        confirmLabel: 'Switch',
        tone: 'danger',
      }))
    ) {
      return;
    }
    try {
      await this.store.switchTo(taskId, terminalId, provider, mode);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
