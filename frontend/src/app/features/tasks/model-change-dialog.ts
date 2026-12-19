import { Component, computed, inject, linkedSignal, signal } from '@angular/core';
import { AgentWork } from '@backend/domain';
import type { WorkOptions } from '@backend/features/agents';
import { Service as TasksService } from '@backend/features/tasks';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TerminalStatesStore } from '@features/layout/terminal-states-store';
import { DialogFrame } from '@shared/dialog-frame';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ModelChoicePicker } from './model-choice-picker';

/**
 * Has the conversation of an agent go on with another model: a running
 * agent restarts on it at once, a stopped one takes it when it starts again.
 */
@Component({
  selector: 'app-model-change-dialog',
  imports: [TranslatePipe, DialogFrame, ModelChoicePicker],
  template: `
    @if (session(); as session) {
      <app-dialog-frame
        [title]="'Model of {agent}' | t: { agent: agents.displayName(session.providerIdentifier) }"
        [width]="480"
        (closed)="close()"
      >
        <app-model-choice-picker
          [providerIdentifier]="session.providerIdentifier"
          [work]="session.work ?? work"
          [(choice)]="choice"
        />
        <p class="field-hint">
          {{
            (running()
              ? 'The agent restarts on it at once and resumes its conversation; in the middle of its work, it goes on with it. The next message reads the whole conversation again, without the prompt cache.'
              : 'The agent takes it when it starts again, resuming its conversation.'
            ) | t
          }}
        </p>
        <ng-container dialog-footer>
          <button type="button" class="button" (click)="close()">{{ 'Cancel' | t }}</button>
          <button
            type="button"
            class="button primary"
            [disabled]="changing()"
            (click)="change(session.taskId, session.terminalId)"
          >
            {{ (running() ? 'Restart on this model' : 'Change the model') | t }}
          </button>
        </ng-container>
      </app-dialog-frame>
    }
  `,
  styles: `
    p {
      margin: 0;
    }
  `,
})
export class ModelChangeDialog {
  private readonly selection = inject(SelectionStore);
  private readonly terminalStates = inject(TerminalStatesStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);
  protected readonly agents = inject(AgentsStore);

  protected readonly work = AgentWork.AgentWorkUser;
  protected readonly session = this.selection.sessionForModel;
  /** The model and effort of the conversation at first; empty for those of the settings. */
  protected readonly choice = linkedSignal<WorkOptions>(() => ({
    model: this.session()?.choice?.model ?? '',
    effort: this.session()?.choice?.effort ?? '',
  }));
  protected readonly running = computed(
    () => this.terminalStates.stateOf(this.session()?.terminalId ?? '').running,
  );
  protected readonly changing = signal(false);

  protected async change(taskId: string, terminalId: string): Promise<void> {
    this.changing.set(true);
    try {
      const { model, effort } = this.choice();
      await this.terminalStates.whileStarting(terminalId, () =>
        TasksService.ChangeModel({ taskId, terminalId, model, effort }),
      );
      this.toasts.show(
        this.i18n.t(
          model
            ? 'The agent goes on with {model}'
            : 'The agent goes on with the model of the settings',
          {
            model,
          },
        ),
      );
      this.close();
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.changing.set(false);
    }
  }

  protected close(): void {
    this.selection.sessionForModel.set(undefined);
  }
}
