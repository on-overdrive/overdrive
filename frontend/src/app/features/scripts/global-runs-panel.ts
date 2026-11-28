import { Component, computed, inject } from '@angular/core';
import { TerminalStatesStore } from '@features/layout/terminal-states-store';
import { TerminalView } from '@features/terminal/terminal-view';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { GlobalRunsStore, type GlobalRun } from './global-runs-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The panel under the workspace where global scripts run, whatever the workspace on screen. */
@Component({
  selector: 'app-global-runs-panel',
  imports: [TranslatePipe, Icon, IconButton, TerminalView],
  template: `
    <header>
      <span class="title"><app-icon name="play" [size]="12" /> {{ 'Scripts' | t }}</span>
      <div class="runs" role="tablist">
        @for (run of store.visibleRuns(); track run.terminalId) {
          <button
            type="button"
            role="tab"
            [attr.aria-selected]="run.terminalId === store.active()?.terminalId"
            (click)="store.activeTerminalId.set(run.terminalId)"
          >
            <span class="dot" [class.running]="running(run)"></span>
            {{ run.script.name }}
          </button>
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
        <p class="exited">Exited with code {{ exitCode(run) }}</p>
      }
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      min-height: 0;
      border-top: 1px solid var(--color-border);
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
      font-size: var(--text-xs);
      font-weight: 600;
      letter-spacing: 0.06em;
      text-transform: uppercase;
    }
    .runs {
      display: flex;
      flex: 1;
      gap: var(--space-1);
      min-width: 0;
      overflow-x: auto;
      scrollbar-width: none;
    }
    .runs button {
      display: inline-flex;
      flex: none;
      align-items: center;
      gap: var(--space-3);
      max-width: 200px;
      height: 24px;
      padding: 0 var(--space-4);
      overflow: hidden;
      border: none;
      border-radius: var(--radius-sm);
      background: none;
      color: var(--color-text-muted);
      font-size: var(--text-sm);
      text-overflow: ellipsis;
      white-space: nowrap;
      cursor: pointer;
    }
    .runs button:hover {
      background: var(--color-hover);
    }
    .runs button[aria-selected='true'] {
      background: var(--color-selection);
      color: var(--color-text-strong);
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
  private readonly terminalStates = inject(TerminalStatesStore);
  /** A new view for each run and each process, so its output starts clean. */
  protected readonly viewKey = computed(() => {
    const run = this.store.active();
    return run ? `${run.terminalId}#${this.terminalStates.stateOf(run.terminalId).generation}` : '';
  });

  protected running(run: GlobalRun): boolean {
    return this.terminalStates.stateOf(run.terminalId).running;
  }

  protected exitCode(run: GlobalRun): number | null {
    const state = this.terminalStates.stateOf(run.terminalId);
    return state.exists ? state.exitCode : null;
  }
}
