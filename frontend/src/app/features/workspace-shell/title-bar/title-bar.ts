import { Component, computed, inject } from '@angular/core';
import { Window } from '@wailsio/runtime';
import { FactoryStore } from '@features/factory/factory-store';
import { PullRequestBoardStore } from '@features/pull-request-board/pull-request-board-store';
import { FactoryExperiment } from '@core/workspace/factory-experiment';
import { PanelsStore } from '@core/workspace/panels-store';
import { PluginInterfaceStore } from '@core/plugins/plugin-interface-store';
import { SidePanelVisibility } from '@core/workspace/side-panel-visibility';
import { IconButton } from '@shared/icon-button/icon-button';
import { KeyboardHint } from '@shared/keyboard-hint/keyboard-hint';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { inDesktopHost, onWindows } from '@core/runtime/desktop-host';
import { WindowControls } from '../window-controls/window-controls';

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
  imports: [TranslatePipe, IconButton, KeyboardHint, WindowControls],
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
  protected readonly factory = inject(FactoryExperiment);
  private readonly factoryStore = inject(FactoryStore);
  /** Escape leaves the factory, as its button, unless it closes something in it first. */
  protected readonly factoryShortcut = computed(() =>
    this.panels.factoryOpen() && !this.factoryStore.covered() ? 'Escape' : '',
  );
  protected readonly sidePanel = inject(SidePanelVisibility);
  protected readonly pullRequests = inject(PullRequestBoardStore);
  protected readonly plugins = inject(PluginInterfaceStore);

  /** Maximises or restores the window, as a double click on a native title bar does. */
  protected toggleMaximise(event: MouseEvent): void {
    const target = event.target instanceof Element ? event.target : undefined;
    const draggable = target ? getComputedStyle(target).getPropertyValue('--wails-draggable') : '';
    if (maximisesOnDoubleClick(this.withWindowControls, draggable)) {
      void Window.ToggleMaximise();
    }
  }
}
