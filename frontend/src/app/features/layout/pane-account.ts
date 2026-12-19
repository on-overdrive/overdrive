import { Component, computed, DestroyRef, effect, inject, input, signal } from '@angular/core';
import type { AgentSessionChangedEvent, Task } from '@backend/domain';
import { Service as SessionsService } from '@backend/features/sessions';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { ACCOUNT_PROVIDER, ClaudeAccountsStore } from '@core/workspace/claude-accounts-store';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { TerminalStatesStore } from './terminal-states-store';

/**
 * Tells, above a Claude Code agent, the Claude account its session runs
 * with; only once the user added a second account.
 */
@Component({
  selector: 'app-pane-account',
  imports: [Icon, TranslatePipe],
  template: `
    @if (name(); as name) {
      <span class="account" [title]="'Claude account' | t">
        <app-icon name="user" [size]="11" />
        {{ name }}
      </span>
    }
  `,
  styles: `
    :host {
      display: inline-flex;
      min-width: 0;
    }
    .account {
      display: inline-flex;
      align-items: center;
      gap: var(--space-2);
      min-width: 0;
      height: 18px;
      padding: 0 var(--space-3);
      overflow: hidden;
      border-radius: 9px;
      background: var(--color-hover);
      color: var(--color-text-muted);
      font-size: var(--text-xs);
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  `,
})
export class PaneAccount {
  readonly task = input.required<Task>();
  readonly terminalId = input.required<string>();
  readonly provider = input.required<string>();

  private readonly accounts = inject(ClaudeAccountsStore);
  private readonly terminalStates = inject(TerminalStatesStore);
  /** The account the latest session of the pane recorded; undefined before it is read. */
  private readonly sessionAccount = signal<string | undefined>(undefined);
  /** Grows on each change of a session of the workspace, to read them again. */
  private readonly sessionChanges = signal(0);

  protected readonly name = computed(() => {
    const recorded = this.sessionAccount();
    if (
      recorded === undefined ||
      this.provider() !== ACCOUNT_PROVIDER ||
      !this.accounts.configured()
    ) {
      return '';
    }
    const identifier = this.accounts.ranWith(recorded);
    return (
      this.accounts.accounts().find((account) => account.identifier === identifier)?.name ?? ''
    );
  });

  constructor() {
    effect(() => {
      const taskId = this.task().id;
      const terminalId = this.terminalId();
      // A new agent in the pane may run with another account.
      this.terminalStates.stateOf(terminalId).generation;
      this.sessionChanges();
      if (this.provider() === ACCOUNT_PROVIDER && this.accounts.configured()) {
        void this.read(taskId, terminalId);
      }
    });
    const stopListening = onRuntimeEvent<AgentSessionChangedEvent>('session:changed', (event) => {
      if (event.taskId === this.task().id) {
        this.sessionChanges.update((count) => count + 1);
      }
    });
    inject(DestroyRef).onDestroy(stopListening);
  }

  private async read(taskId: string, terminalId: string): Promise<void> {
    try {
      const sessions = (await SessionsService.List(taskId)) ?? [];
      // The latest session comes first.
      const session = sessions.find((candidate) => candidate.terminalId === terminalId);
      this.sessionAccount.set(session ? (session.account ?? '') : undefined);
    } catch {
      // Without its session, the pane names no account.
    }
  }
}
