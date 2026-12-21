import { Component, input, output } from '@angular/core';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/**
 * Shown over the agent pane when no agent runs: start fresh or resume; while
 * one starts, only that it starts. It covers the chat as well as the terminal.
 */
@Component({
  selector: 'app-agent-launcher-overlay',
  imports: [TranslatePipe, Icon],
  templateUrl: './agent-launcher-overlay.html',
  styleUrl: './agent-launcher-overlay.css',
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
