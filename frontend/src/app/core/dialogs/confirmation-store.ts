import { Injectable, signal } from '@angular/core';

/** A question asked before a destructive action. */
export interface Confirmation {
  title: string;
  message: string;
  confirmLabel: string;
  tone: 'primary' | 'danger';
  /** Only an acknowledgement button, for a warning. */
  acknowledgeOnly?: boolean;
  resolve: (confirmed: boolean) => void;
}

/** Asks the user to confirm an action through the confirmation dialog. */
@Injectable({ providedIn: 'root' })
export class ConfirmationStore {
  readonly pending = signal<Confirmation | undefined>(undefined);

  ask(options: Omit<Confirmation, 'resolve'>): Promise<boolean> {
    return new Promise((resolve) => this.pending.set({ ...options, resolve }));
  }

  answer(confirmed: boolean): void {
    this.pending()?.resolve(confirmed);
    this.pending.set(undefined);
  }
}
