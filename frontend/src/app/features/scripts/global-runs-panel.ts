import { Component, computed, inject, signal } from '@angular/core';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { TerminalStatesStore } from '@features/layout/terminal-states-store';
import { TerminalView } from '@features/terminal/terminal-view';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { MiddleClick } from '@shared/middle-click';
import { AgentsStore } from '@core/workspace/agents-store';
import { GlobalRunsStore, type GlobalRun } from './global-runs-store';
import { ScriptRepairStore } from './script-repair-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The panel under the workspace where global scripts run, whatever the workspace on screen. */
@Component({
  selector: 'app-global-runs-panel',
  imports: [TranslatePipe, Icon, IconButton, MiddleClick, TerminalView],
  template: `
    <header>
      <span class="title"><app-icon name="play" [size]="12" /> {{ 'Scripts' | t }}</span>
      <div class="runs" role="tablist">
        @for (run of store.visibleRuns(); track run.terminalId) {
          <div
            class="run"
            role="tab"
            tabindex="0"
            [attr.aria-selected]="run.terminalId === store.active()?.terminalId"
            draggable="true"
            [class.drop-before]="isIndicated(run, false)"
            [class.drop-after]="isIndicated(run, true)"
            (dragstart)="startDrag($event, run)"
            (dragend)="endDrag()"
            (dragover)="hover($event, run)"
            (drop)="drop($event)"
            (click)="store.activeTerminalId.set(run.terminalId)"
            (keydown.enter)="store.activeTerminalId.set(run.terminalId)"
            (appMiddleClick)="closeUnpinned(run, $event)"
            (contextmenu)="openMenu($event, run)"
          >
            <span class="dot" [class.running]="running(run)"></span>
            <span class="name">{{ run.script.name }}</span>
            @if (run.pinned) {
              <app-icon class="pin" name="pin" [size]="12" [title]="'Pinned' | t" />
            } @else {
              <button
                type="button"
                class="close"
                [attr.aria-label]="'Close this run' | t"
                (click)="close(run, $event)"
              >
                <app-icon name="close" [size]="12" />
              </button>
            }
          </div>
        }
      </div>
      @if (store.active(); as run) {
        @if (running(run)) {
          <app-icon-button icon="stop" label="Stop" [size]="14" (pressed)="store.stop(run)" />
        } @else {
          <app-icon-button
            icon="refresh"
            label="Run again"
            [size]="14"
            (pressed)="store.again(run)"
          />
        }
        <app-icon-button
          icon="trash"
          label="Close this run"
          [size]="14"
          (pressed)="store.remove(run)"
        />
      }
      <app-icon-button
        icon="chevronDown"
        label="Hide the scripts panel"
        [size]="14"
        (pressed)="store.open.set(false)"
      />
    </header>
    @if (store.active(); as run) {
      @for (view of [viewKey()]; track view) {
        <app-terminal-view class="terminal" [terminalId]="run.terminalId" [focused]="true" />
      }
      @if (!running(run) && exitCode(run) !== null) {
        <div class="exited">
          <span>Exited with code {{ exitCode(run) }}</span>
          @if (exitCode(run) !== 0 && repairs.scriptFailed(run.terminalId)) {
            <button
              type="button"
              class="button small"
              (click)="repairs.repairScript(run.terminalId)"
            >
              <app-icon name="sparkle" [size]="12" />
              {{ 'Ask {agent} to fix it' | t: { agent: defaultAgent() } }}
            </button>
          }
        </div>
      }
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      min-height: 0;
      overflow: hidden;
      border-radius: var(--radius-lg);
      background: var(--color-background);
    }
    header {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      height: 34px;
      padding: 0 var(--space-3) 0 var(--space-5);
      border-bottom: 1px solid var(--color-border);
    }
    .title {
      display: inline-flex;
      flex: none;
      align-items: center;
      gap: var(--space-2);
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
      font-weight: 500;
    }
    .runs {
      display: flex;
      flex: 1;
      gap: var(--space-1);
      min-width: 0;
      overflow-x: auto;
    }
    .run {
      position: relative;
      display: inline-flex;
      flex: none;
      align-items: center;
      gap: var(--space-3);
      max-width: 220px;
      height: 24px;
      padding: 0 var(--space-2) 0 var(--space-4);
      border-radius: var(--radius-sm);
      color: var(--color-text-muted);
      font-size: var(--text-sm);
      cursor: pointer;
    }
    .run:hover {
      background: var(--color-hover);
    }
    .run[aria-selected='true'] {
      background: var(--color-selection);
      color: var(--color-text-strong);
    }
    .name {
      min-width: 0;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .close {
      display: inline-flex;
      flex: none;
      align-items: center;
      justify-content: center;
      width: 18px;
      height: 18px;
      padding: 0;
      border: none;
      border-radius: var(--radius-sm);
      background: none;
      color: var(--color-text-subtle);
      cursor: pointer;
      opacity: 0;
    }
    .run:hover .close,
    .run[aria-selected='true'] .close,
    .close:focus-visible {
      opacity: 1;
    }
    .close:hover {
      background: var(--color-active);
      color: var(--color-text-strong);
    }
    .pin {
      width: 18px;
      color: var(--color-text-subtle);
    }
    .run.drop-before::before,
    .run.drop-after::after {
      position: absolute;
      top: 3px;
      bottom: 3px;
      width: 2px;
      border-radius: 1px;
      background: var(--color-accent);
      content: '';
    }
    .run.drop-before::before {
      left: -2px;
    }
    .run.drop-after::after {
      right: -2px;
    }
    .dot {
      flex: none;
      width: 6px;
      height: 6px;
      border-radius: 50%;
      background: var(--color-status-idle);
    }
    .dot.running {
      background: var(--color-status-running);
    }
    .terminal {
      flex: 1;
      min-height: 0;
      padding: var(--space-2) var(--space-4);
    }
    .exited {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: var(--space-4);
      margin: 0;
      padding: var(--space-2) var(--space-5);
      border-top: 1px solid var(--color-border);
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
  `,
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
