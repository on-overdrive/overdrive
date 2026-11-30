import { Component, computed, inject } from '@angular/core';
import { PullRequestBoardStore } from '@features/pull-request-board/pull-request-board-store';
import { ScriptsMenu } from '@features/scripts/scripts-menu';
import { ThemeStore } from '@core/theme/theme-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { IconButton } from '@shared/icon-button';
import { KeyboardHint } from '@shared/keyboard-hint';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { inDesktopHost, onWindows } from '@core/runtime/desktop-host';
import { WindowControls } from './window-controls';

/** The draggable top bar with the palette entry and the global toggles. */
@Component({
  selector: 'app-title-bar',
  imports: [TranslatePipe, IconButton, KeyboardHint, WindowControls],
  templateUrl: './title-bar.html',
  styleUrl: './title-bar.css',
  host: { '[class.with-window-controls]': 'withWindowControls' },
})
export class TitleBar {
  /** The window of Windows has no frame: the title bar draws its buttons. */
  protected readonly withWindowControls = inDesktopHost() && onWindows();
  protected readonly panels = inject(PanelsStore);
  protected readonly scriptsMenu = inject(ScriptsMenu);
  protected readonly themeStore = inject(ThemeStore);
  protected readonly pullRequests = inject(PullRequestBoardStore);
  protected readonly appearanceIcon = computed(() => {
    const preference = this.themeStore.preference();
    return preference === 'system' ? 'monitor' : preference === 'dark' ? 'moon' : 'sun';
  });
}
