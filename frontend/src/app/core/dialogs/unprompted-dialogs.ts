import { computed, DestroyRef, inject, Injectable, signal } from '@angular/core';

/**
 * Tells when a dialog nobody asked for, such as the cleanup of old branches,
 * may open on its own: never over another dialog, nor in the session of the
 * setup, where it is secondary. A dialog the user asks for does not check it.
 */
@Injectable({ providedIn: 'root' })
export class UnpromptedDialogs {
  private readonly openDialogs = signal(0);
  private readonly silenced = signal(false);

  /** Whether a dialog is open; one being closed still is, until it leaves the page. */
  readonly someOpen = computed(() => this.openDialogs() > 0);
  readonly allowed = computed(() => !this.silenced() && !this.someOpen());

  /** Keeps them closed until the next launch. */
  silenceForSession(): void {
    this.silenced.set(true);
  }

  /** Counts the dialog whose constructor calls this as open, until it is destroyed. */
  trackOpenDialog(): void {
    this.openDialogs.update((count) => count + 1);
    inject(DestroyRef).onDestroy(() => this.openDialogs.update((count) => count - 1));
  }
}
