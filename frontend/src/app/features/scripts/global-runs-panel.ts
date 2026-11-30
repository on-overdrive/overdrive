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
          <div
            class="run"
            role="tab"
            tabindex="0"
            [attr.aria-selected]="run.terminalId === store.active()?.terminalId"
            (click)="store.activeTerminalId.set(run.terminalId)"
            (keydown.enter)="store.activeTerminalId.set(run.terminalId)"
          >
            <span class="dot" [class.running]="running(run)"></span>
            <span class="name">{{ run.script.name }}</span>
            <button
              type="button"
              class="close"
              [attr.aria-label]="'Close this run' | t"
              (click)="close(run, $event)"
            >
              <app-icon name="close" [size]="12" />
            </button>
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
    }
    .run {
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

  protected close(run: GlobalRun, event: MouseEvent): void {
    event.stopPropagation();
    void this.store.remove(run);
  }

  protected running(run: GlobalRun): boolean {
    return this.terminalStates.stateOf(run.terminalId).running;
  }

  protected exitCode(run: GlobalRun): number | null {
    const state = this.terminalStates.stateOf(run.terminalId);
    return state.exists ? state.exitCode : null;
  }
}
