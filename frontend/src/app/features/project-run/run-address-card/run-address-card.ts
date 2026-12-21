import { Component, inject, input } from '@angular/core';
import { Clipboard } from '@wailsio/runtime';
import { ToastStore } from '@core/notifications/toast-store';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { openExternalUrl } from '@core/runtime/external-link';

/** Where the running project answers, to open it in the browser or copy its address. */
@Component({
  selector: 'app-run-address-card',
  imports: [Icon, IconButton, TranslatePipe],
  templateUrl: './run-address-card.html',
  styleUrl: './run-address-card.css',
})
export class RunAddressCard {
  readonly addresses = input.required<string[]>();
  private readonly toasts = inject(ToastStore);

  protected async open(address: string): Promise<void> {
    try {
      await openExternalUrl(address);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected async copy(address: string): Promise<void> {
    try {
      await Clipboard.SetText(address);
      this.toasts.show('Copied', 'success');
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
