import { Component, input, output } from '@angular/core';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The bar over a pane whose process exited: its code, and what to do next. */
@Component({
  selector: 'app-pane-exit-bar',
  imports: [Icon, TranslatePipe],
  templateUrl: './pane-exit-bar.html',
  styleUrl: './pane-exit-bar.css',
})
export class PaneExitBar {
  readonly exitCode = input(0);
  /** The agent asked to fix what failed; empty when nothing can be fixed. */
  readonly repairAgent = input('');
  /** Whether the pane runs a shell, which starts again. */
  readonly restartable = input(false);
  readonly repaired = output();
  readonly restarted = output();
}
