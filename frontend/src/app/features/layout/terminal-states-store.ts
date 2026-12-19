import { Injectable, signal, untracked } from '@angular/core';
import {
  WorktreeCreationStep,
  type AgentSessionChangedEvent,
  type TerminalExitedEvent,
  type TerminalProgramChangedEvent,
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
  /** The agent the user started in this shell, such as claude typed at the prompt. */
  detectedProvider: string;
}

const MISSING: TerminalState = {
  exists: false,
  running: false,
  exitCode: 0,
  generation: 0,
  detectedProvider: '',
};

/** The terminal identifier of the agent of a task, as the backend names it. */
export function agentTerminalId(taskId: string): string {
  return `${taskId}:agent`;
}

/** The terminal identifier of the setup script of a task. */
export function setupTerminalId(taskId: string): string {
  return `${taskId}:setup`;
}

/** Tracks whether the terminal of each pane exists, runs, and runs an agent. */
@Injectable({ providedIn: 'root' })
export class TerminalStatesStore {
  readonly states = signal<Record<string, TerminalState>>({});
  /**
   * The terminals an agent is starting in: a resume first weighs its cost,
   * then the agent takes a moment to come up.
   */
  private readonly startingTerminals = signal<ReadonlySet<string>>(new Set());

  constructor() {
    onRuntimeEvent<TerminalExitedEvent>('terminal:exited', (event) =>
      this.patch(event.terminalId, {
        exists: true,
        running: false,
        exitCode: event.exitCode,
        detectedProvider: '',
      }),
    );
    onRuntimeEvent<TerminalProgramChangedEvent>('terminal:program-changed', (event) =>
      this.patch(event.terminalId, { detectedProvider: event.providerIdentifier }),
    );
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
    const description = await TerminalService.Describe(terminalId);
    // Read after the call, never before: an effect calling refresh would
    // otherwise track the states it sets below and refresh again forever.
    const previous = untracked(() => this.stateOf(terminalId));
    if (!description.exists) {
      const missing = { ...MISSING, generation: previous.generation };
      this.set(terminalId, missing);
      return missing;
    }
    const startedAgain = description.running && previous.exists && !previous.running;
    const state: TerminalState = {
      exists: true,
      running: description.running,
      exitCode: description.exitCode,
      detectedProvider: description.detectedProvider,
      generation: startedAgain ? previous.generation + 1 : previous.generation,
    };
    this.set(terminalId, state);
    return state;
  }

  /** Whether an agent is starting in the terminal. */
  starting(terminalId: string): boolean {
    return this.startingTerminals().has(terminalId);
  }

  /**
   * Starts an agent in a terminal, which shows as starting until it runs,
   * fails or the start is called off.
   */
  async whileStarting(terminalId: string, start: () => Promise<void>): Promise<void> {
    this.startingTerminals.update((terminals) => new Set(terminals).add(terminalId));
    try {
      await start();
      await this.refresh(terminalId);
    } finally {
      this.startingTerminals.update((terminals) => {
        const remaining = new Set(terminals);
        remaining.delete(terminalId);
        return remaining;
      });
    }
  }

  /** Records a shell its view just started, keeping the same view. */
  markStarted(terminalId: string): void {
    this.patch(terminalId, { exists: true, running: true, exitCode: 0 });
  }

  /** Stops a terminal; a later one under the same identifier gets a new view. */
  async close(terminalId: string): Promise<void> {
    if (inDesktopHost()) {
      await TerminalService.Close(terminalId);
    }
    this.set(terminalId, { ...MISSING, generation: this.stateOf(terminalId).generation + 1 });
  }

  private patch(terminalId: string, changes: Partial<TerminalState>): void {
    this.set(terminalId, { ...this.stateOf(terminalId), ...changes });
  }

  private set(terminalId: string, state: TerminalState): void {
    this.states.update((states) => ({ ...states, [terminalId]: state }));
  }
}
