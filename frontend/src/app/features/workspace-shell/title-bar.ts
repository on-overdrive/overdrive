import { Component, computed, inject, signal } from '@angular/core';
import { Window } from '@wailsio/runtime';
import { PullRequestBoardStore } from '@features/pull-request-board/pull-request-board-store';
import { ScriptsMenu } from '@features/scripts/scripts-menu';
import { ThemeStore } from '@core/theme/theme-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { IconButton } from '@shared/icon-button';
import { KeyboardHint } from '@shared/keyboard-hint';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { inDesktopHost, onWindows } from '@core/runtime/desktop-host';
import { NotificationHistoryStore } from '@core/notifications/notification-history-store';
import { NotificationPanel } from './notification-panel';
import { WindowControls } from './window-controls';

/**
 * Whether a double click maximises the window: on a frameless window, where
 * the runtime leaves it to the page outside macOS, and on a free part of the
 * bar, the one that drags the window, not on its buttons.
 */
export function maximisesOnDoubleClick(frameless: boolean, draggable: string): boolean {
  return frameless && draggable.trim() === 'drag';
}

/** The draggable top bar with the palette entry and the global toggles. */
@Component({
  selector: 'app-title-bar',
  imports: [TranslatePipe, IconButton, KeyboardHint, WindowControls, NotificationPanel],
  templateUrl: './title-bar.html',
  styleUrl: './title-bar.css',
  host: {
    '[class.with-window-controls]': 'withWindowControls',
    '(dblclick)': 'toggleMaximise($event)',
  },
})
export class TitleBar {
  /** The window of Windows has no frame: the title bar draws its buttons. */
  protected readonly withWindowControls = inDesktopHost() && onWindows();
  protected readonly panels = inject(PanelsStore);
  protected readonly scriptsMenu = inject(ScriptsMenu);
  protected readonly themeStore = inject(ThemeStore);
  protected readonly pullRequests = inject(PullRequestBoardStore);
  protected readonly history = inject(NotificationHistoryStore);
  protected readonly notificationsOpen = signal(false);
  /** Past this many unread notifications, the badge shows "99+". */
  protected readonly maximumBadgeCount = 99;
  protected readonly appearanceIcon = computed(() => {
    const preference = this.themeStore.preference();
    return preference === 'system' ? 'monitor' : preference === 'dark' ? 'moon' : 'sun';
  });

  /** Maximises or restores the window, as a double click on a native title bar does. */
  protected toggleMaximise(event: MouseEvent): void {
    const target = event.target instanceof Element ? event.target : undefined;
    const draggable = target ? getComputedStyle(target).getPropertyValue('--wails-draggable') : '';
    if (maximisesOnDoubleClick(this.withWindowControls, draggable)) {
      void Window.ToggleMaximise();
    }
  }
}
