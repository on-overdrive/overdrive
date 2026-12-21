import { Component, computed, inject, linkedSignal, signal } from '@angular/core';
import { Action, Decision } from '@backend/features/sshconnections';
import { SSHConnectionsStore } from '@core/integrations/ssh-connections-store';
import { ToastStore } from '@core/notifications/toast-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** What each action asks, as the prompt says it. */
const ACTION_QUESTIONS: Record<Action, string> = {
  [Action.$zero]: 'wants to use {connection}',
  [Action.ActionRun]: 'wants to run a command on {connection}',
  [Action.ActionUpload]: 'wants to upload to {connection}',
  [Action.ActionDownload]: 'wants to download from {connection}',
  [Action.ActionForward]: 'wants to forward a port of {connection}',
};

/**
 * The oldest request of an agent to use an SSH connection, with what the
 * agent asks and why, and the answers: deny, once, for the task, for the
 * project. The agent waits until the user answers.
 */
@Component({
  selector: 'app-ssh-access-prompt',
  imports: [TranslatePipe, Icon],
  template: `
    @if (request(); as request) {
      <section class="prompt" role="alertdialog" [attr.aria-label]="'SSH access request' | t">
        <header>
          <app-icon name="terminal" [size]="14" />
          <span class="title">{{ 'SSH access' | t }}</span>
          @if (count() > 1) {
            <span class="count">{{ '1 of {count}' | t: { count: count() } }}</span>
          }
        </header>
        <p class="question">
          <button type="button" class="task" (click)="openTask(request.taskId)">
            {{ request.taskTitle }}
          </button>
          {{ questions[request.action] | t: { connection: request.connectionName } }}
        </p>
        <pre class="detail monospace">{{ request.detail }}</pre>
        @if (request.reason) {
          <p class="reason">“{{ request.reason }}”</p>
        }
        @if (request.passphraseRefused) {
          <p class="refused" role="alert">{{ 'This passphrase does not open the key' | t }}</p>
        }
        @if (needsSecret()) {
          <input
            class="text-input"
            type="password"
            autocomplete="off"
            [placeholder]="
              request.needsPassphrase
                ? ('Passphrase of the key {key}, not saved'
                  | t: { key: request.lockedKey || request.connectionName })
                : ('Password of {connection}, not saved'
                  | t: { connection: request.connectionName })
            "
            [attr.aria-label]="(request.needsPassphrase ? 'Passphrase of the key' : 'Password') | t"
            [value]="password()"
            (input)="password.set($any($event.target).value)"
            (keydown.enter)="answerable() && decide(once)"
          />
        }
        <div class="answers">
          <button
            type="button"
            class="button small ghost"
            [disabled]="busy()"
            (click)="decide(deny)"
          >
            {{ 'Deny' | t }}
          </button>
          <span class="spacer"></span>
          @if (!request.granted) {
            <button
              type="button"
              class="button small"
              [disabled]="!answerable()"
              (click)="decide(project)"
            >
              {{ 'Always for this project' | t }}
            </button>
            <button
              type="button"
              class="button small"
              [disabled]="!answerable()"
              (click)="decide(task)"
            >
              {{ 'For this task' | t }}
            </button>
          }
          <button
            type="button"
            class="button small primary"
            [disabled]="!answerable()"
            (click)="decide(once)"
          >
            {{ (request.granted ? 'Connect' : 'Allow once') | t }}
          </button>
        </div>
      </section>
    }
  `,
  styles: `
    .prompt {
      position: fixed;
      right: var(--space-6);
      bottom: calc(var(--status-bar-height) + var(--space-3));
      z-index: 112;
      display: flex;
      flex-direction: column;
      gap: var(--space-4);
      width: 460px;
      max-width: calc(100vw - 2 * var(--space-6));
      padding: var(--space-5);
      border: 1px solid var(--color-border-strong);
      border-radius: var(--radius-lg);
      background: var(--color-surface-raised);
      box-shadow: var(--shadow-overlay);
      animation: rise var(--duration-fast) ease-out;
    }
    header {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
      font-weight: 500;
    }
    .count {
      margin-left: auto;
      font-weight: 400;
    }
    p {
      margin: 0;
      line-height: 1.5;
    }
    .question {
      color: var(--color-text);
    }
    .task {
      padding: 0;
      border: none;
      background: none;
      color: var(--color-text-strong);
      font: inherit;
      font-weight: 600;
      cursor: pointer;
    }
    .task:hover {
      text-decoration: underline;
    }
    .detail {
      max-height: 120px;
      margin: 0;
      overflow: auto;
      padding: var(--space-3) var(--space-4);
      border-radius: var(--radius-md);
      background: var(--color-surface);
      color: var(--color-text-strong);
      font-size: var(--text-sm);
      white-space: pre-wrap;
      word-break: break-all;
    }
    .reason {
      color: var(--color-text-muted);
      font-size: var(--text-sm);
    }
    .refused {
      color: var(--color-danger);
      font-size: var(--text-sm);
    }
    .answers {
      display: flex;
      flex-wrap: wrap;
      gap: var(--space-3);
    }
    .spacer {
      flex: 1;
    }
    @keyframes rise {
      from {
        opacity: 0;
        transform: translateY(6px);
      }
    }
  `,
})
export class SSHAccessPrompt {
  private readonly store = inject(SSHConnectionsStore);
  private readonly tasks = inject(TasksStore);
  private readonly actions = inject(WorkspaceActions);
  private readonly toasts = inject(ToastStore);
  protected readonly questions = ACTION_QUESTIONS;
  protected readonly deny = Decision.DecisionDeny;
  protected readonly once = Decision.DecisionOnce;
  protected readonly task = Decision.DecisionTask;
  protected readonly project = Decision.DecisionProject;
  protected readonly busy = signal(false);
  protected readonly request = computed(() => this.store.requests()[0]);
  /** Whether the request on screen waits for a password or a passphrase. */
  protected readonly needsSecret = computed(() => {
    const request = this.request();
    return !!request && (request.needsPassword || request.needsPassphrase);
  });
  /** The password or the passphrase typed for the request on screen. */
  protected readonly password = linkedSignal({
    source: () => this.request()?.id,
    computation: () => '',
  });
  protected readonly answerable = computed(
    () => !this.busy() && (!this.needsSecret() || this.password() !== ''),
  );
  protected readonly count = computed(() => this.store.requests().length);

  protected async decide(decision: Decision): Promise<void> {
    const request = this.request();
    if (!request) {
      return;
    }
    this.busy.set(true);
    try {
      await this.store.decide(request.id, decision, decision === this.deny ? '' : this.password());
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.busy.set(false);
    }
  }

  protected openTask(taskId: string): void {
    const task = this.tasks.tasks().find((candidate) => candidate.id === taskId);
    if (task) {
      void this.actions.jumpTo(task);
    }
  }
}
