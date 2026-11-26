import { Component, inject } from '@angular/core';
import { ToastStore } from '@core/notifications/toast-store';

/** The short messages at the bottom of the window. */
@Component({
  selector: 'app-toast-stack',
  template: `
    @for (toast of toasts.toasts(); track toast.identifier) {
      <div
        class="toast"
        [attr.data-tone]="toast.tone"
        role="status"
        (click)="toasts.dismiss(toast.identifier)"
      >
        {{ toast.message }}
      </div>
    }
  `,
  styles: `
    :host {
      position: fixed;
      right: var(--space-6);
      bottom: calc(var(--status-bar-height) + var(--space-6));
      z-index: 150;
      display: flex;
      flex-direction: column;
      gap: var(--space-3);
      max-width: 420px;
    }
    .toast {
      padding: var(--space-4) var(--space-5);
      border: 1px solid var(--color-border);
      border-left: 3px solid var(--color-info);
      border-radius: var(--radius-md);
      background: var(--color-surface-raised);
      box-shadow: var(--shadow-overlay);
      cursor: pointer;
      user-select: text;
    }
    .toast[data-tone='success'] {
      border-left-color: var(--color-success);
    }
    .toast[data-tone='error'] {
      border-left-color: var(--color-danger);
    }
  `,
})
export class ToastStack {
  protected readonly toasts = inject(ToastStore);
}
