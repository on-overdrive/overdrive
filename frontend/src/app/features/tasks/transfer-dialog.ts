import { Component, computed, inject, linkedSignal, signal } from '@angular/core';
import type { AgentSession } from '@backend/domain';
import { Service as TasksService } from '@backend/features/tasks';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { ClaudeAccountsStore } from '@core/workspace/claude-accounts-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { LayoutsStore } from '@features/layout/layouts-store';
import { TerminalStatesStore } from '@features/layout/terminal-states-store';
import { DialogFrame } from '@shared/dialog-frame';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu';
import { AgentPicker } from './agent-picker';
import { transferDestinations } from './transfer-destinations';

/** The agent whose Claude account can be chosen. */
const ACCOUNT_PROVIDER = 'claude-code';

/** Hands the work of a session over to another agent, in its worktree or another one. */
@Component({
  selector: 'app-transfer-dialog',
  imports: [TranslatePipe, DialogFrame, AgentPicker, SelectMenu],
  template: `
    @if (session(); as session) {
      <app-dialog-frame [title]="'Transfer to another agent' | t" [width]="520" (closed)="close()">
        @if (providers().length > 1) {
          <app-agent-picker [providers]="providers()" [(value)]="providerIdentifier" />
        }
        @if (choosesAccount()) {
          <div class="field">
            <span class="field-label">{{ 'Claude account' | t }}</span>
            <app-select-menu
              [label]="'Claude account' | t"
              [options]="accountOptions()"
              [(value)]="account"
            />
          </div>
        }
        @if (destinations().length > 1) {
          <div class="field">
            <span class="field-label">{{ 'Worktree' | t }}</span>
            <app-select-menu
              [label]="'Worktree' | t"
              [options]="destinations()"
              [(value)]="destinationId"
            />
          </div>
        }
        <label>
          <span class="field-label">{{ 'What is left to do (optional)' | t }}</span>
          <textarea
            class="input"
            rows="4"
            [value]="notes()"
            (input)="notes.set($any($event.target).value)"
          ></textarea>
        </label>
        <p class="field-hint">
          {{
            (elsewhere()
              ? 'The current agent stops if it is running. The new one starts in the other worktree and is told where the changes are: those not committed stay in this one. It also reads the previous conversation, when available.'
              : 'The current agent stops if it is running. The new one starts in a new tab and reads the changes and, when available, the previous conversation.'
            ) | t
          }}
        </p>
        <ng-container dialog-footer>
          <button type="button" class="button" (click)="close()">{{ 'Cancel' | t }}</button>
          <button
            type="button"
            class="button primary"
            [disabled]="!providerIdentifier() || transferring()"
            (click)="transfer(session)"
          >
            {{ (transferring() ? 'Starting…' : 'Transfer') | t }}
          </button>
        </ng-container>
      </app-dialog-frame>
    }
  `,
  styles: `
    label,
    .field {
      display: flex;
      flex-direction: column;
      gap: var(--space-3);
    }
    app-select-menu {
      width: 100%;
    }
    textarea {
      resize: vertical;
    }
    p {
      margin: 0;
    }
  `,
})
export class TransferDialog {
  private readonly selection = inject(SelectionStore);
  private readonly layouts = inject(LayoutsStore);
  private readonly terminalStates = inject(TerminalStatesStore);
  private readonly toasts = inject(ToastStore);
  private readonly agents = inject(AgentsStore);
  private readonly tasks = inject(TasksStore);
  private readonly i18n = inject(I18nStore);
  private readonly claudeAccounts = inject(ClaudeAccountsStore);
  private readonly projects = inject(ProjectsStore);

  protected readonly session = this.selection.sessionForTransfer;
  /** The agents that can be told to take over. */
  protected readonly providers = computed(() =>
    this.agents.usable().filter((provider) => provider.supportsPrompt),
  );
  /**
   * Starts on an installed agent other than the one of the session; with a
   * second Claude account, Claude Code goes on with the other one.
   */
  protected readonly providerIdentifier = linkedSignal(() => {
    const current = this.session()?.providerIdentifier;
    if (current === ACCOUNT_PROVIDER && this.claudeAccounts.configured()) {
      return current;
    }
    // With a single agent, the session goes on with it, in another worktree.
    return (
      this.providers().find((provider) => provider.identifier !== current)?.identifier ??
      this.providers()[0]?.identifier ??
      ''
    );
  });
  protected readonly destinations = computed(() =>
    transferDestinations(this.tasks.tasks(), this.session()?.taskId ?? '', {
      current: this.i18n.t('This worktree'),
      projectFolder: this.i18n.t('Project folder'),
    }),
  );
  /** The task whose worktree the new agent works in, that of the session at first. */
  protected readonly destinationId = linkedSignal(() => this.session()?.taskId ?? '');
  protected readonly elsewhere = computed(() => this.destinationId() !== this.session()?.taskId);
  /** The Claude account can be chosen only once the user added one. */
  protected readonly choosesAccount = computed(
    () => this.claudeAccounts.configured() && this.providerIdentifier() === ACCOUNT_PROVIDER,
  );
  protected readonly accountOptions = computed<SelectMenuOption<string>[]>(() =>
    this.claudeAccounts
      .accounts()
      .map((account) => ({ value: account.identifier, label: account.name })),
  );
  /**
   * The account of the new agent: from Claude Code, another one than the
   * session's, to go on with another subscription; else that of the project.
   */
  protected readonly account = linkedSignal(() => {
    const session = this.session();
    if (!session) {
      return '';
    }
    if (session.providerIdentifier === ACCOUNT_PROVIDER) {
      const current = this.claudeAccounts.ranWith(session.account ?? '');
      const other = this.claudeAccounts
        .accounts()
        .find((account) => account.identifier !== current);
      return other?.identifier ?? current;
    }
    const projectId = this.tasks.tasks().find((task) => task.id === session.taskId)?.projectId;
    const project = this.projects.projects().find((candidate) => candidate.id === projectId);
    return this.claudeAccounts.resolve(project?.claudeAccount ?? '');
  });
  protected readonly notes = signal('');
  protected readonly transferring = signal(false);

  protected async transfer(session: AgentSession): Promise<void> {
    this.transferring.set(true);
    const provider = this.providerIdentifier();
    const destinationId = this.destinationId();
    let terminalId = '';
    try {
      this.selection.select(destinationId);
      terminalId = await this.layouts.openAgentTab(
        destinationId,
        this.agents.displayName(provider),
        provider,
      );
      await TasksService.Transfer({
        taskId: session.taskId,
        sessionId: session.id,
        destinationTaskId: destinationId,
        terminalId,
        providerIdentifier: provider,
        notes: this.notes(),
        account: this.choosesAccount() ? this.account() : null,
      });
      await this.terminalStates.refresh(session.terminalId);
      await this.terminalStates.refresh(terminalId);
      this.close();
    } catch (error) {
      // The tab opened for the new agent would stay empty.
      if (terminalId) {
        this.layouts.close(destinationId, terminalId);
      }
      this.selection.select(session.taskId);
      this.toasts.showFailure(error);
    } finally {
      this.transferring.set(false);
    }
  }

  protected close(): void {
    this.selection.sessionForTransfer.set(undefined);
  }
}
