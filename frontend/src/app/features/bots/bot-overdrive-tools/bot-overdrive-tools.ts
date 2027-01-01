import { Component, inject, input, output, signal } from '@angular/core';
import { Service as TasksService, type OverdriveTool } from '@backend/features/tasks';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { Icon } from '@shared/icon/icon';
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
  templateUrl: './bot-overdrive-tools.html',
  styleUrls: ['../bot-settings-card.css', './bot-overdrive-tools.css'],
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
