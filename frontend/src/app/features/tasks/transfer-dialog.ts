import { Component, computed, inject, linkedSignal, signal } from '@angular/core';
import type { AgentSession } from '@backend/domain';
import { Service as TasksService } from '@backend/features/tasks';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { LayoutsStore } from '@features/layout/layouts-store';
import { TerminalStatesStore } from '@features/layout/terminal-states-store';
import { DialogFrame } from '@shared/dialog-frame';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { AgentPicker } from './agent-picker';

/** Hands the work of a session over to another agent. */
@Component({
  selector: 'app-transfer-dialog',
  imports: [TranslatePipe, DialogFrame, AgentPicker],
  template: `
    @if (session(); as session) {
      <app-dialog-frame [title]="'Transfer to another agent' | t" [width]="520" (closed)="close()">
        <app-agent-picker [providers]="providers()" [(value)]="providerIdentifier" />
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
            'The current agent stops if it is running. The new one starts in a new tab and reads the changes and, when available, the previous conversation.'
              | t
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
    label {
      display: flex;
      flex-direction: column;
      gap: var(--space-3);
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

  protected readonly session = this.selection.sessionForTransfer;
  /** The agents that can be told to take over. */
  protected readonly providers = computed(() =>
    this.agents.providers().filter((provider) => provider.supportsPrompt),
  );
  /** Starts on an installed agent other than the one of the session. */
  protected readonly providerIdentifier = linkedSignal(
    () =>
      this.providers().find(
        (provider) =>
          provider.installed && provider.identifier !== this.session()?.providerIdentifier,
      )?.identifier ?? '',
  );
  protected readonly notes = signal('');
  protected readonly transferring = signal(false);

  protected async transfer(session: AgentSession): Promise<void> {
    this.transferring.set(true);
    const provider = this.providerIdentifier();
    let terminalId = '';
    try {
      this.selection.select(session.taskId);
      terminalId = await this.layouts.openAgentTab(
        session.taskId,
        this.agents.displayName(provider),
        provider,
      );
      await TasksService.Transfer({
        taskId: session.taskId,
        sessionId: session.id,
        terminalId,
        providerIdentifier: provider,
        notes: this.notes(),
      });
      await this.terminalStates.refresh(session.terminalId);
      await this.terminalStates.refresh(terminalId);
      this.close();
    } catch (error) {
      // The tab opened for the new agent would stay empty.
      if (terminalId) {
        this.layouts.close(session.taskId, terminalId);
      }
      this.toasts.showFailure(error);
    } finally {
      this.transferring.set(false);
    }
  }

  protected close(): void {
    this.selection.sessionForTransfer.set(undefined);
  }
}
