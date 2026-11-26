import { Injectable, signal } from '@angular/core';
import { readFailure } from '@core/runtime/failure';

const TOAST_DURATION_MILLISECONDS = 5000;

/** A short message shown at the bottom of the window. */
export interface Toast {
  identifier: number;
  message: string;
  tone: 'information' | 'success' | 'error';
}

/** Shows short messages that disappear on their own. */
@Injectable({ providedIn: 'root' })
export class ToastStore {
  readonly toasts = signal<Toast[]>([]);
  private nextIdentifier = 1;

  show(message: string, tone: Toast['tone'] = 'information'): void {
    const toast: Toast = { identifier: this.nextIdentifier++, message, tone };
    this.toasts.update((toasts) => [...toasts, toast]);
    setTimeout(() => this.dismiss(toast.identifier), TOAST_DURATION_MILLISECONDS);
  }

  /** Shows the readable message of a failed backend call. */
  showFailure(error: unknown): void {
    this.show(readFailure(error).message, 'error');
  }

  dismiss(identifier: number): void {
    this.toasts.update((toasts) => toasts.filter((toast) => toast.identifier !== identifier));
  }
}
