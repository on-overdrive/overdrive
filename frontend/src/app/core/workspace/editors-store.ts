import { Injectable, signal } from '@angular/core';
import { Service as EditorsService, type Editor } from '@backend/features/editors';
import { inDesktopHost } from '@core/runtime/desktop-host';

/** The editors installed on the computer, read again when the window regains focus. */
@Injectable({ providedIn: 'root' })
export class EditorsStore {
  readonly editors = signal<Editor[]>([]);

  constructor() {
    void this.refresh();
    // An editor installed meanwhile shows up the next time the user comes back.
    window.addEventListener('focus', () => void this.refresh());
  }

  async refresh(): Promise<void> {
    if (inDesktopHost()) {
      this.editors.set((await EditorsService.Available()) ?? []);
    }
  }

  open(identifier: string, folder: string): Promise<void> {
    return EditorsService.Open(identifier, folder);
  }

  reveal(folder: string): Promise<void> {
    return EditorsService.Reveal(folder);
  }
}
