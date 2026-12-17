import { Component, inject, input } from '@angular/core';
import { Clipboard } from '@wailsio/runtime';
import { ToastStore } from '@core/notifications/toast-store';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { openExternalUrl } from '@core/runtime/external-link';

/** Where the running project answers, to open it in the browser or copy its address. */
@Component({
  selector: 'app-run-address-card',
  imports: [Icon, IconButton, TranslatePipe],
  template: `
    <span class="label">{{ 'The project answers at' | t }}</span>
    @for (address of addresses(); track address) {
      <span class="address">
        <button
          type="button"
          class="link"
          [title]="'Open {url}' | t: { url: address }"
          (click)="open(address)"
        >
          {{ address }}
          <app-icon name="external" [size]="12" />
        </button>
        <app-icon-button
          icon="copy"
          label="Copy the address"
          [size]="14"
          (pressed)="copy(address)"
        />
      </span>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex: none;
      flex-wrap: wrap;
      align-items: center;
      gap: var(--space-2) var(--space-4);
      margin: 0 var(--space-4) var(--space-3);
      padding: var(--space-2) var(--space-4);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
      background: var(--color-surface);
      font-size: var(--text-sm);
    }
    .label {
      color: var(--color-text-muted);
    }
    .address {
      display: inline-flex;
      align-items: center;
      min-width: 0;
    }
    .link {
      display: inline-flex;
      align-items: center;
      gap: var(--space-2);
      min-width: 0;
      padding: 0;
      border: none;
      background: none;
      color: var(--color-accent);
      font-family: var(--font-mono);
      font-size: var(--text-sm);
      overflow-wrap: anywhere;
      cursor: pointer;
    }
    .link:hover {
      text-decoration: underline;
    }
  `,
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
