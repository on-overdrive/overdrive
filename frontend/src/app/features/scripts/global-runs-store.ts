import { Injectable, computed, inject, signal } from '@angular/core';
import { Scope, Service as ScriptsService, type Script } from '@backend/features/scripts';
import { Service as TerminalService } from '@backend/features/terminals';
import { ToastStore } from '@core/notifications/toast-store';
import { TerminalStatesStore } from '@features/layout/terminal-states-store';

/** Where the preference to open the panel when a script starts is kept. */
const OPEN_ON_START_STORAGE_KEY = 'overdrive.scripts.open-panel-on-start';

/** The character Ctrl+C sends to a terminal. */
const INTERRUPT = '\x03';

/** A run of a global script, in a terminal of no workspace. */
export interface GlobalRun {
  terminalId: string;
  script: Script;
  /** A run out of sight stays off the panel until the user asks to see it. */
  hidden: boolean;
  /** A pinned run comes first and has no close button on its tab. */
  pinned: boolean;
  /** Starts the run again, for a run that is not a saved script, such as an SSH session. */
  rerun?: () => Promise<string | undefined>;
}

/**
 * The global scripts that ran, shown in the scripts panel whatever the
 * workspace on screen.
 */
@Injectable({ providedIn: 'root' })
export class GlobalRunsStore {
  private readonly terminalStates = inject(TerminalStatesStore);
  private readonly toasts = inject(ToastStore);

  readonly runs = signal<GlobalRun[]>([]);
  readonly activeTerminalId = signal('');
  readonly open = signal(false);
  /** Whether a script starting opens the panel; otherwise it runs out of sight. */
  readonly openOnStart = signal(readOpenOnStart());
  /** The runs the panel lists. */
  readonly visibleRuns = computed(() => this.runs().filter((run) => !run.hidden));
  readonly active = computed(
    () =>
      this.visibleRuns().find((run) => run.terminalId === this.activeTerminalId()) ??
      this.visibleRuns()[0],
  );
  readonly runningCount = computed(
    () =>
      this.visibleRuns().filter((run) => this.terminalStates.stateOf(run.terminalId).running)
        .length,
  );

  /**
   * Starts a run and returns its terminal, or nothing when it could not
   * start. The panel shows it when reveal is true; a hidden run stays off the
   * panel until shown.
   */
  async run(script: Script, reveal: boolean, hidden = false): Promise<string | undefined> {
    const terminalId = crypto.randomUUID();
    try {
      await ScriptsService.Run({
        scriptId: script.id,
        terminalId,
        taskId: '',
        workspaceDirectory: '',
      });
      await this.terminalStates.refresh(terminalId);
      this.runs.update((runs) => [...runs, { terminalId, script, hidden, pinned: false }]);
      if (reveal) {
        this.show(terminalId);
      } else if (!this.open() && !hidden) {
        this.activeTerminalId.set(terminalId);
      }
      return terminalId;
    } catch (error) {
      this.toasts.showFailure(error);
      return undefined;
    }
  }

  /**
   * Shows in the panel a terminal started elsewhere, under a name, with how
   * to start it again.
   */
  async adopt(
    terminalId: string,
    name: string,
    rerun: () => Promise<string | undefined>,
  ): Promise<void> {
    await this.terminalStates.refresh(terminalId);
    const script: Script = {
      id: '',
      name,
      interpreter: '',
      scope: Scope.ScopeGlobal,
      hideTerminal: false,
      workingDirectory: '',
      content: '',
      updatedAt: '',
      lastRunAt: null,
    };
    this.runs.update((runs) => [
      ...runs,
      { terminalId, script, hidden: false, pinned: false, rerun },
    ]);
    this.show(terminalId);
  }

  show(terminalId: string): void {
    this.runs.update((runs) =>
      runs.map((run) => (run.terminalId === terminalId ? { ...run, hidden: false } : run)),
    );
    this.activeTerminalId.set(terminalId);
    this.open.set(true);
  }

  setOpenOnStart(open: boolean): void {
    this.openOnStart.set(open);
    try {
      localStorage.setItem(OPEN_ON_START_STORAGE_KEY, String(open));
    } catch {
      // The choice applies to this session only.
    }
  }

  /** Whether a run is in the panel, to show it. */
  has(terminalId: string): boolean {
    return this.runs().some((run) => run.terminalId === terminalId);
  }

  /** Runs the script of a finished run again, in place of it: same position, same pin. */
  async again(run: GlobalRun): Promise<void> {
    await this.terminalStates.close(run.terminalId);
    const terminalId = await (run.rerun ? run.rerun() : this.run(run.script, true));
    this.runs.update((runs) => {
      const started = runs.find((candidate) => candidate.terminalId === terminalId);
      const others = runs.filter((candidate) => candidate.terminalId !== terminalId);
      if (!started) {
        return others.filter((candidate) => candidate.terminalId !== run.terminalId);
      }
      return others.map((candidate) =>
        candidate.terminalId === run.terminalId ? { ...started, pinned: run.pinned } : candidate,
      );
    });
  }

  togglePin(run: GlobalRun): void {
    this.runs.update((runs) =>
      pinnedFirst(
        runs.map((candidate) =>
          candidate.terminalId === run.terminalId
            ? { ...candidate, pinned: !candidate.pinned }
            : candidate,
        ),
      ),
    );
  }

  /** Moves a run before or after another; a run stays among the pinned or the unpinned. */
  move(terminalId: string, targetId: string, after: boolean): void {
    this.runs.update((runs) => {
      const moved = runs.find((run) => run.terminalId === terminalId);
      if (!moved || terminalId === targetId) {
        return runs;
      }
      const others = runs.filter((run) => run.terminalId !== terminalId);
      const target = others.findIndex((run) => run.terminalId === targetId);
      if (target < 0) {
        return runs;
      }
      others.splice(after ? target + 1 : target, 0, moved);
      return pinnedFirst(others);
    });
  }

  /** Interrupts the run as Ctrl+C would, keeping its output on screen. */
  async stop(run: GlobalRun): Promise<void> {
    try {
      await TerminalService.Write(run.terminalId, INTERRUPT);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  /** Stops the run if needed and forgets it. */
  async remove(run: GlobalRun): Promise<void> {
    await this.terminalStates.close(run.terminalId);
    this.runs.update((runs) => runs.filter((candidate) => candidate.terminalId !== run.terminalId));
    if (this.visibleRuns().length === 0) {
      this.open.set(false);
    }
  }
}

function pinnedFirst(runs: GlobalRun[]): GlobalRun[] {
  return [...runs.filter((run) => run.pinned), ...runs.filter((run) => !run.pinned)];
}

function readOpenOnStart(): boolean {
  try {
    return localStorage.getItem(OPEN_ON_START_STORAGE_KEY) !== 'false';
  } catch {
    return true;
  }
}
