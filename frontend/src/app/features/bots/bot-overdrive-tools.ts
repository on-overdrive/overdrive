import { Component, inject, input, output, signal } from '@angular/core';
import { Service as TasksService, type OverdriveTool } from '@backend/features/tasks';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ToastStore } from '@core/notifications/toast-store';

/** A tool of Overdrive switched for one bot. */
export interface OverdriveToolSwitch {
  name: string;
  offered: boolean;
}

/** The tools of the MCP server of Overdrive, each with a switch for one bot. */
@Component({
  selector: 'app-bot-overdrive-tools',
  imports: [TranslatePipe, Icon],
  template: `
    <h3 class="card-title">{{ 'Overdrive tools' | t }}</h3>
    <div class="card">
      <button
        type="button"
        class="row unfold"
        [attr.aria-expanded]="expanded()"
        (click)="expanded.set(!expanded())"
      >
        <span class="row-text">
          <span class="row-label">{{
            '{offered} of {total} tools on'
              | t: { offered: tools().length - leftOut().length, total: tools().length }
          }}</span>
          <span class="row-hint">{{
            'What the bot can do in Overdrive, on top of the tools turned off for every agent in Token savings'
              | t
          }}</span>
        </span>
        <app-icon [name]="expanded() ? 'chevronDown' : 'chevronRight'" [size]="12" />
      </button>
      @if (expanded()) {
        @if (!canLeaveOut()) {
          <p class="note">
            {{ 'This agent cannot leave a tool out: it gets all the tools of Overdrive.' | t }}
          </p>
        }
        @for (tool of tools(); track tool.name) {
          <label class="row">
            <span class="row-text">
              <span class="row-label tool-name">{{ tool.name }}</span>
              <span class="row-hint">{{ tool.description }}</span>
            </span>
            <input
              type="checkbox"
              class="switch"
              [checked]="!leftOut().includes(tool.name) || !canLeaveOut()"
              [disabled]="!canLeaveOut()"
              (change)="toolChange.emit({ name: tool.name, offered: $any($event.target).checked })"
            />
          </label>
        }
      }
    </div>
  `,
  styleUrl: './bot-settings-card.css',
  styles: `
    .unfold {
      width: 100%;
      border: none;
      background: none;
      color: inherit;
      font: inherit;
      text-align: start;
      cursor: pointer;
    }
    .tool-name {
      font-family: var(--font-mono);
      font-size: var(--text-sm);
    }
    .note {
      margin: 0;
      padding: var(--space-4) var(--space-6) 0;
      border-top: 1px solid var(--color-border);
      color: var(--color-warning);
      font-size: var(--text-sm);
    }
  `,
})
export class BotOverdriveTools {
  /** The tools of Overdrive the bot leaves out. */
  readonly leftOut = input<string[]>([]);
  readonly canLeaveOut = input(true);
  readonly toolChange = output<OverdriveToolSwitch>();

  private readonly toasts = inject(ToastStore);
  protected readonly tools = signal<OverdriveTool[]>([]);
  protected readonly expanded = signal(false);

  constructor() {
    if (inDesktopHost()) {
      TasksService.OverdriveTools().then(
        (tools) => this.tools.set(tools ?? []),
        (error) => this.toasts.showFailure(error),
      );
    }
  }
}
