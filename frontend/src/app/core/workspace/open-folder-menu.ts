import { inject, Injectable } from '@angular/core';
import type { MenuItem } from '@core/dialogs/context-menu-store';
import { ToastStore } from '@core/notifications/toast-store';
import { onMacOS } from '@core/runtime/desktop-host';
import { I18nStore } from '@shared/i18n/i18n-store';
import { EditorsStore } from './editors-store';

/** The ways to open a folder: in each installed editor, or in the file manager. */
@Injectable({ providedIn: 'root' })
export class OpenFolderMenu {
  private readonly editors = inject(EditorsStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);

  itemsFor(folder: string): MenuItem[] {
    const run = (operation: () => Promise<void>) => () =>
      void operation().catch((error) => this.toasts.showFailure(error));
    return [
      ...this.editors.editors().map((editor) => ({
        label: this.i18n.t('Open in {name}', { name: editor.name }),
        icon: 'external' as const,
        run: run(() => this.editors.open(editor.identifier, folder)),
      })),
      {
        label: onMacOS() ? 'Reveal in Finder' : 'Show in the file manager',
        icon: 'folder' as const,
        run: run(() => this.editors.reveal(folder)),
      },
    ];
  }
}
