import { effect, inject, Injectable, signal, type Signal } from '@angular/core';
import {
  Service as SandboxExitsService,
  type Decision,
  type Exit,
  type Grant,
} from '@backend/features/sandboxexits';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';

/**
 * The commands agents ask to run outside their sandbox, and those allowed for
 * good, which run without asking.
 */
@Injectable({ providedIn: 'root' })
export class SandboxExitsStore {
  private readonly toasts = inject(ToastStore);
  /** The commands waiting for an answer, the oldest first. */
  readonly exits = signal<Exit[]>([]);
  readonly grants = signal<Grant[]>([]);
  /** The requests a chat or the factory shows, by the view that does. */
  private readonly shown = signal<ReadonlyMap<object, readonly Exit[]>>(new Map());

  constructor() {
    void this.refresh();
    onRuntimeEvent('sandbox:exits-changed', () => void this.refresh());
  }

  async refresh(): Promise<void> {
    if (!inDesktopHost()) {
      return;
    }
    const [exits, grants] = await Promise.all([
      SandboxExitsService.PendingExits(),
      SandboxExitsService.Grants(),
    ]);
    this.exits.set(exits ?? []);
    this.grants.set(grants ?? []);
  }

  async decide(exitId: string, decision: Decision): Promise<void> {
    // The request leaves at once, so that it is not answered twice.
    this.exits.update((exits) => exits.filter((exit) => exit.id !== exitId));
    try {
      await SandboxExitsService.Decide(exitId, decision);
    } catch (error) {
      this.toasts.showFailure(error);
      await this.refresh();
    }
  }

  async revoke(grantId: string): Promise<void> {
    try {
      await SandboxExitsService.RevokeGrant(grantId);
      await this.refresh();
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  /** Whether a view on screen shows a request, which needs no prompt then. */
  isShown(exit: Exit): boolean {
    return [...this.shown().values()].some((exits) => exits.some(({ id }) => id === exit.id));
  }

  /** Notes the requests the calling component shows, for as long as it lives. */
  showIn(view: object, exits: Signal<readonly Exit[]>): void {
    effect((onCleanup) => {
      const shown = exits();
      this.shown.update((views) => new Map(views).set(view, shown));
      onCleanup(() =>
        this.shown.update((views) => {
          const next = new Map(views);
          next.delete(view);
          return next;
        }),
      );
    });
  }
}
