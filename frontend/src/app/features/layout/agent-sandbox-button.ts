import { Component, computed, effect, inject, input } from '@angular/core';
import { ToastStore } from '@core/notifications/toast-store';
import { SandboxSettingStore } from '@core/workspace/sandbox-setting-store';
import { IconButton } from '@shared/icon-button/icon-button';
import { TerminalStatesStore } from './terminal-states-store';
import { AgentSandboxStore } from './agent-sandbox-store';

/**
 * The lock of an agent pane: closed and green while the agent runs in a
 * sandbox, open and red otherwise. It shows once the Sandbox setting of the agent is on. A click restarts the agent out of it or into it, resuming its conversation.
 */
@Component({
  selector: 'app-agent-sandbox-button',
  imports: [IconButton],
  host: { '[class.sandboxed]': 'sandboxed()' },
  template: `
    @if (shown()) {
      <app-icon-button
        [icon]="sandboxed() ? 'lock' : 'unlock'"
        [label]="label()"
        [size]="14"
        [active]="sandboxed()"
        [disabled]="store.isRestarting(terminalId())"
        (pressed)="toggle()"
      />
    }
  `,
  styles: `
    :host {
      display: contents;
      --icon-button-color: var(--color-danger);
    }
    :host(.sandboxed) {
      --icon-button-color: var(--color-success);
    }
  `,
})
export class AgentSandboxButton {
  readonly taskId = input.required<string>();
  readonly terminalId = input.required<string>();
  readonly provider = input.required<string>();
  /** Whether the agent runs, for a view that knows it; else read from its terminal. */
  readonly running = input<boolean | undefined>(undefined);

  protected readonly store = inject(AgentSandboxStore);
  private readonly setting = inject(SandboxSettingStore);
  private readonly terminalStates = inject(TerminalStatesStore);
  private readonly toasts = inject(ToastStore);

  protected readonly sandboxed = computed(() => this.store.sandboxOf(this.terminalId()) === 'on');
  protected readonly shown = computed(
    () =>
      this.store.canSandbox(this.provider()) &&
      (this.setting.isEnabled(this.provider()) || this.sandboxed()) &&
      (this.running() ?? this.terminalStates.stateOf(this.terminalId()).running) &&
      this.store.sandboxOf(this.terminalId()) !== '',
  );
  protected readonly label = computed(() =>
    this.sandboxed()
      ? 'Sandboxed: its commands write only to the worktree. Restart the agent without the sandbox'
      : 'Not sandboxed. Restart the agent in a sandbox, where its commands write only to the worktree',
  );

  constructor() {
    effect(() => this.store.watch(this.taskId()));
  }

  protected async toggle(): Promise<void> {
    try {
      await this.store.toggle(this.taskId(), this.terminalId());
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
