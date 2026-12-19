import { Component, computed, input, output, signal } from '@angular/core';
import type { McpServer } from '@core/workspace/mcp-servers-store';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** A tool switched for one bot. */
export interface ToolSwitch {
  name: string;
  offered: boolean;
}

/**
 * An MCP server of the library for one bot: a switch to give it, and once
 * unfolded, a switch for each of its tools.
 */
@Component({
  selector: 'app-bot-server-row',
  imports: [TranslatePipe, Icon],
  template: `
    <div class="head">
      <button
        type="button"
        class="unfold"
        [disabled]="tools().length === 0"
        [attr.aria-expanded]="expanded()"
        [attr.aria-label]="'Tools of {name}' | t: { name: server().name }"
        (click)="expanded.set(!expanded())"
      >
        <app-icon [name]="expanded() ? 'chevronDown' : 'chevronRight'" [size]="12" />
      </button>
      <span class="row-text">
        <span class="row-label">{{ server().name }}</span>
        <span class="row-hint">{{
          hint() | t: { count: tools().length, offered: offered() }
        }}</span>
      </span>
      <input
        type="checkbox"
        class="switch"
        [attr.aria-label]="'Give {name} to this bot' | t: { name: server().name }"
        [checked]="given() && server().enabled"
        [disabled]="!server().enabled || !available()"
        (change)="givenChange.emit($any($event.target).checked)"
      />
    </div>
    @if (expanded()) {
      <ul>
        @if (!canLeaveOut()) {
          <li class="note">
            {{ 'This agent cannot leave a tool out: it gets all the tools of the server.' | t }}
          </li>
        }
        @for (tool of tools(); track tool.name) {
          <li>
            <label>
              <span class="row-text">
                <span class="tool-name">{{ tool.name }}</span>
                @if (tool.description) {
                  <span class="row-hint">{{ tool.description }}</span>
                }
              </span>
              <input
                type="checkbox"
                class="switch"
                [checked]="!leftOut().includes(tool.name) || !canLeaveOut()"
                [disabled]="!given() || !canLeaveOut()"
                (change)="
                  toolChange.emit({ name: tool.name, offered: $any($event.target).checked })
                "
              />
            </label>
          </li>
        }
      </ul>
    }
  `,
  styles: `
    :host {
      display: block;
    }
    .head {
      display: flex;
      align-items: center;
      gap: var(--space-4);
      min-height: 52px;
      padding: var(--space-5) var(--space-6) var(--space-5) var(--space-4);
    }
    .unfold {
      display: grid;
      flex: none;
      place-items: center;
      width: 24px;
      height: 24px;
      border: none;
      border-radius: var(--radius-sm);
      background: none;
      color: var(--color-text-muted);
      cursor: pointer;
    }
    .unfold:hover:not(:disabled) {
      background: var(--color-hover);
    }
    .unfold:disabled {
      opacity: 0.3;
      cursor: default;
    }
    .row-text {
      display: flex;
      flex: 1;
      flex-direction: column;
      gap: var(--space-1);
      min-width: 0;
    }
    .row-label {
      overflow: hidden;
      color: var(--color-text-strong);
      font-weight: 500;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .row-hint {
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
    ul {
      margin: 0;
      padding: var(--space-2) var(--space-6) var(--space-5) var(--space-8);
      list-style: none;
    }
    li label {
      display: flex;
      align-items: center;
      gap: var(--space-5);
      padding: var(--space-3) 0;
    }
    .tool-name {
      overflow: hidden;
      color: var(--color-text);
      font-family: var(--font-mono);
      font-size: var(--text-sm);
      text-overflow: ellipsis;
    }
    .note {
      padding: var(--space-3) 0 var(--space-4);
      color: var(--color-warning);
      font-size: var(--text-sm);
    }
  `,
})
export class BotServerRow {
  readonly server = input.required<McpServer>();
  /** Whether the bot gets the server. */
  readonly given = input.required<boolean>();
  /** The tools of the server the bot leaves out. */
  readonly leftOut = input<string[]>([]);
  /** Whether the agent of the bot can take a server without some of its tools. */
  readonly canLeaveOut = input(true);
  /** Whether the agent of the bot takes the servers of the library at all. */
  readonly available = input(true);
  readonly givenChange = output<boolean>();
  readonly toolChange = output<ToolSwitch>();

  protected readonly expanded = signal(false);
  protected readonly tools = computed(() => this.server().check?.tools ?? []);
  protected readonly offered = computed(() =>
    this.canLeaveOut()
      ? this.tools().filter((tool) => !this.leftOut().includes(tool.name)).length
      : this.tools().length,
  );
  protected readonly hint = computed(() => {
    if (!this.server().enabled) {
      return 'Off in Skills & tools';
    }
    if (this.tools().length === 0) {
      return 'Tools not listed yet';
    }
    return this.given() ? '{offered} of {count} tools' : '{count} tools';
  });
}
