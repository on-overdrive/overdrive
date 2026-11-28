import { Component, computed, inject } from '@angular/core';
import { PullRequestBoardStore } from '@features/pull-request-board/pull-request-board-store';
import { ScriptsMenu } from '@features/scripts/scripts-menu';
import { ThemeStore } from '@core/theme/theme-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { IconButton } from '@shared/icon-button';
import { KeyboardHint } from '@shared/keyboard-hint';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The draggable top bar with the palette entry and the global toggles. */
@Component({
  selector: 'app-title-bar',
  imports: [TranslatePipe, IconButton, KeyboardHint],
  templateUrl: './title-bar.html',
  styleUrl: './title-bar.css',
})
export class TitleBar {
  protected readonly panels = inject(PanelsStore);
  protected readonly scriptsMenu = inject(ScriptsMenu);
  protected readonly themeStore = inject(ThemeStore);
  protected readonly pullRequests = inject(PullRequestBoardStore);
  protected readonly appearanceIcon = computed(() => {
    const preference = this.themeStore.preference();
    return preference === 'system' ? 'monitor' : preference === 'dark' ? 'moon' : 'sun';
  });
}
