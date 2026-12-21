import { Component, input, output } from '@angular/core';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/**
 * Shown over the agent pane when no agent runs: start fresh or resume; while
 * one starts, only that it starts. It covers the chat as well as the terminal.
 */
@Component({
  selector: 'app-agent-launcher-overlay',
  imports: [TranslatePipe, Icon],
  template: `
    <div class="card">
      @if (starting()) {
        <p class="title">{{ 'Starting…' | t }}</p>
        @if (sandboxed()) {
          <p class="muted">
            {{ 'The first start in the sandbox prepares it, which can take a minute' | t }}
          </p>
        }
      } @else {
        <p class="title">{{ (exited() ? 'The agent stopped' : 'The agent is not running') | t }}</p>
        @if (exited()) {
          <p class="muted">Exit code {{ exitCode() }}. Its output stays above.</p>
        }
        <div class="actions">
          @if (canResume()) {
            <button type="button" class="button primary" (click)="resumed.emit()">
              <app-icon name="resume" [size]="14" /> {{ 'Resume the last session' | t }}
            </button>
          }
          <button
            type="button"
            class="button"
            [class.primary]="!canResume()"
            (click)="started.emit()"
          >
            <app-icon name="play" [size]="14" /> {{ 'Start a new session' | t }}
          </button>
        </div>
      }
    </div>
  `,
  styles: `
    :host {
      position: absolute;
      z-index: 2;
      inset: 0;
      display: flex;
      align-items: center;
      justify-content: center;
      padding: var(--space-6);
      pointer-events: none;
    }
    .card {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: var(--space-4);
      max-width: 100%;
      padding: var(--space-6) var(--space-7);
      text-align: center;
      border-radius: var(--radius-lg);
      background: color-mix(in srgb, var(--color-text) 6%, var(--color-terminal-background));
      pointer-events: auto;
    }
    .title {
      margin: 0;
      color: var(--color-text-strong);
      font-weight: 600;
    }
    p {
      margin: 0;
    }
    .actions {
      display: flex;
      flex-wrap: wrap;
      justify-content: center;
      gap: var(--space-4);
    }
  `,
})
export class AgentLauncherOverlay {
  readonly canResume = input(true);
  readonly starting = input(false);
  /** Whether agents may start in the sandbox Overdrive prepares. */
  readonly sandboxed = input(false);
  readonly exited = input(false);
  readonly exitCode = input(0);
  readonly started = output<void>();
  readonly resumed = output<void>();
}
