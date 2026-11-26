import { Injectable, signal } from '@angular/core';
import {
  WorktreeCreationStep,
  type AgentSessionChangedEvent,
  type TerminalExitedEvent,
  type WorktreeCreationProgressEvent,
} from '@backend/domain';
import { Service as TerminalService } from '@backend/features/terminals';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';

/**
 * What the interface knows about a backend terminal. The generation grows
 * each time a new process starts under the same identifier, so its view is
 * created again instead of skipping the new output.
 */
export interface TerminalState {
  exists: boolean;
  running: boolean;
  exitCode: number;
  generation: number;
}

const MISSING: TerminalState = { exists: false, running: false, exitCode: 0, generation: 0 };

/** The terminal identifier of the agent of a task, as the backend names it. */
export function agentTerminalId(taskId: string): string {
  return `${taskId}:agent`;
}

/** The terminal identifier of the setup script of a task. */
export function setupTerminalId(taskId: string): string {
  return `${taskId}:setup`;
}

/** Tracks whether the terminal of each pane exists and runs. */
@Injectable({ providedIn: 'root' })
export class TerminalStatesStore {
  readonly states = signal<Record<string, TerminalState>>({});

  constructor() {
    onRuntimeEvent<TerminalExitedEvent>('terminal:exited', (event) => {
      const previous = this.stateOf(event.terminalId);
      this.set(event.terminalId, {
        ...previous,
        exists: true,
        running: false,
        exitCode: event.exitCode,
      });
    });
    onRuntimeEvent<AgentSessionChangedEvent>(
      'session:changed',
      (event) => void this.refresh(agentTerminalId(event.taskId)),
    );
    onRuntimeEvent<WorktreeCreationProgressEvent>('worktree:creation-progress', (event) => {
      if (event.step === WorktreeCreationStep.WorktreeCreationStepRunningSetup) {
        void this.refresh(setupTerminalId(event.taskId));
      }
    });
  }

  stateOf(terminalId: string): TerminalState {
    return this.states()[terminalId] ?? MISSING;
  }

  async refresh(terminalId: string): Promise<TerminalState> {
    if (!inDesktopHost()) {
      return MISSING;
    }
    const previous = this.stateOf(terminalId);
    try {
      const description = await TerminalService.Describe(terminalId);
      if (!description.exists) {
        this.set(terminalId, { ...MISSING, generation: previous.generation });
        return MISSING;
      }
      const startedAgain = description.running && !previous.running;
      const state: TerminalState = {
        exists: true,
        running: description.running,
        exitCode: description.exitCode,
        generation: startedAgain ? previous.generation + 1 : Math.max(previous.generation, 1),
      };
      this.set(terminalId, state);
      return state;
    } catch {
      this.set(terminalId, { ...MISSING, generation: previous.generation });
      return MISSING;
    }
  }

  /** Starts a shell for a pane, unless its terminal already exists. */
  async ensureShell(terminalId: string, taskId: string, workingDirectory: string): Promise<void> {
    const state = await this.refresh(terminalId);
    if (state.exists || !inDesktopHost()) {
      return;
    }
    await TerminalService.OpenShell({ terminalId, taskId, workingDirectory, columns: 0, rows: 0 });
    await this.refresh(terminalId);
  }

  async close(terminalId: string): Promise<void> {
    if (inDesktopHost()) {
      await TerminalService.Close(terminalId);
    }
    this.set(terminalId, { ...MISSING, generation: this.stateOf(terminalId).generation });
  }

  private set(terminalId: string, state: TerminalState): void {
    this.states.update((states) => ({ ...states, [terminalId]: state }));
  }
}
