import { Component, computed, inject, signal } from '@angular/core';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { TerminalStatesStore } from '@features/layout/terminal-states-store';
import { TerminalView } from '@features/terminal/terminal-view/terminal-view';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { MiddleClick } from '@shared/middle-click';
import { AgentsStore } from '@core/workspace/agents-store';
import { GlobalRunsStore, type GlobalRun } from '../global-runs-store';
import { ScriptRepairStore } from '../script-repair-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The panel under the workspace where global scripts run, whatever the workspace on screen. */
@Component({
  selector: 'app-global-runs-panel',
  imports: [TranslatePipe, Icon, IconButton, MiddleClick, TerminalView],
  templateUrl: './global-runs-panel.html',
  styleUrl: './global-runs-panel.css',
})
export class GlobalRunsPanel {
  protected readonly store = inject(GlobalRunsStore);
  protected readonly repairs = inject(ScriptRepairStore);
  private readonly agents = inject(AgentsStore);
  /** The agent asked to fix a failed script. */
  protected readonly defaultAgent = computed(() =>
    this.agents.displayName(this.agents.defaultProvider()),
  );
  private readonly terminalStates = inject(TerminalStatesStore);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly dragged = signal<GlobalRun | undefined>(undefined);
  /** Where the dragged run would land: before or after this run. */
  private readonly indicator = signal<{ terminalId: string; after: boolean } | undefined>(
    undefined,
  );
  /** A new view for each run and each process, so its output starts clean. */
  protected readonly viewKey = computed(() => {
    const run = this.store.active();
    return run ? `${run.terminalId}#${this.terminalStates.stateOf(run.terminalId).generation}` : '';
  });

  protected close(run: GlobalRun, event: MouseEvent): void {
    event.stopPropagation();
    void this.store.remove(run);
  }

  /** A pinned run has no close button: the wheel leaves it too. */
  protected closeUnpinned(run: GlobalRun, event: MouseEvent): void {
    if (!run.pinned) {
      this.close(run, event);
    }
  }

  protected openMenu(event: MouseEvent, run: GlobalRun): void {
    this.contextMenu.openAt(event, [
      {
        label: run.pinned ? 'Unpin' : 'Pin',
        icon: run.pinned ? 'unpin' : 'pin',
        run: () => this.store.togglePin(run),
      },
      { label: 'Close this run', icon: 'close', run: () => void this.store.remove(run) },
    ]);
  }

  protected startDrag(event: DragEvent, run: GlobalRun): void {
    this.dragged.set(run);
    event.dataTransfer?.setData('text/plain', run.script.name);
    if (event.dataTransfer) {
      event.dataTransfer.effectAllowed = 'move';
    }
  }

  protected endDrag(): void {
    this.dragged.set(undefined);
    this.indicator.set(undefined);
  }

  /** A run drops among the runs of its kind: pinned with pinned, others with others. */
  protected hover(event: DragEvent, run: GlobalRun): void {
    const dragged = this.dragged();
    if (!dragged || dragged.pinned !== run.pinned) {
      return;
    }
    event.preventDefault();
    const bounds = (event.currentTarget as HTMLElement).getBoundingClientRect();
    const after = event.clientX > bounds.left + bounds.width / 2;
    this.indicator.set({ terminalId: run.terminalId, after });
  }

  protected drop(event: DragEvent): void {
    const dragged = this.dragged();
    const indicator = this.indicator();
    if (dragged && indicator) {
      event.preventDefault();
      this.store.move(dragged.terminalId, indicator.terminalId, indicator.after);
    }
    this.endDrag();
  }

  protected isIndicated(run: GlobalRun, after: boolean): boolean {
    const indicator = this.indicator();
    return (
      indicator?.terminalId === run.terminalId &&
      indicator.after === after &&
      this.dragged()?.terminalId !== run.terminalId
    );
  }

  protected running(run: GlobalRun): boolean {
    return this.terminalStates.stateOf(run.terminalId).running;
  }

  protected exitCode(run: GlobalRun): number | null {
    const state = this.terminalStates.stateOf(run.terminalId);
    return state.exists ? state.exitCode : null;
  }
}
