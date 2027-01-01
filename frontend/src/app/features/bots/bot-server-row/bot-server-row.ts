import { Component, computed, input, output, signal } from '@angular/core';
import type { McpServer } from '@core/workspace/mcp-servers-store';
import { Icon } from '@shared/icon/icon';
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
  templateUrl: './bot-server-row.html',
  styleUrl: './bot-server-row.css',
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
