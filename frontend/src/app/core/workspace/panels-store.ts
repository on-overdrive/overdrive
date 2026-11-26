import { Injectable, signal } from '@angular/core';

const SIDE_PANEL_STORAGE_KEY = 'gouvern-ai.side-panel';

/** Side panel tabs. */
export type SidePanelTab = 'changes' | 'commit' | 'context' | 'sessions';

/** Which panels and overlays are open. */
@Injectable({ providedIn: 'root' })
export class PanelsStore {
  readonly sidePanelOpen = signal(readSidePanelPreference());
  readonly sidePanelTab = signal<SidePanelTab>('changes');
  readonly paletteOpen = signal(false);
  readonly settingsOpen = signal(false);

  toggleSidePanel(): void {
    this.sidePanelOpen.update((open) => !open);
    try {
      localStorage.setItem(SIDE_PANEL_STORAGE_KEY, String(this.sidePanelOpen()));
    } catch {
      // The choice applies to this session only.
    }
  }

  showSidePanel(tab: SidePanelTab): void {
    this.sidePanelTab.set(tab);
    if (!this.sidePanelOpen()) {
      this.toggleSidePanel();
    }
  }
}

function readSidePanelPreference(): boolean {
  try {
    return localStorage.getItem(SIDE_PANEL_STORAGE_KEY) !== 'false';
  } catch {
    return true;
  }
}
