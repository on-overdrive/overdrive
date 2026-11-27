import { Component, inject } from '@angular/core';
import { ToastStore, type Toast } from '@core/notifications/toast-store';
import { Icon, type IconName } from '@shared/icon';

const TONE_ICONS: Record<Toast['tone'], IconName> = {
  information: 'bell',
  success: 'check',
  error: 'close',
};

/** The short messages at the bottom of the window. */
@Component({
  selector: 'app-toast-stack',
  imports: [Icon],
  template: `
    @for (toast of toasts.toasts(); track toast.identifier) {
      <div
        class="toast"
        [attr.data-tone]="toast.tone"
        role="status"
        (click)="toasts.dismiss(toast.identifier)"
      >
        <app-icon class="tone" [name]="toneIcons[toast.tone]" [size]="14" />
        <span>{{ toast.message }}</span>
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
      display: flex;
      align-items: flex-start;
      gap: var(--space-4);
      padding: var(--space-4) var(--space-5);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
      background: var(--color-surface-raised);
      box-shadow: var(--shadow-overlay);
      cursor: pointer;
      user-select: text;
    }
    /* The tone shows in a small icon, not in a coloured edge. */
    .tone {
      margin-top: 2px;
      color: var(--color-info);
    }
    .toast[data-tone='success'] .tone {
      color: var(--color-success);
    }
    .toast[data-tone='error'] .tone {
      color: var(--color-danger);
    }
  `,
})
export class ToastStack {
  protected readonly toasts = inject(ToastStore);
  protected readonly toneIcons = TONE_ICONS;
}
